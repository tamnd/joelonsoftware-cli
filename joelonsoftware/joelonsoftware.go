// Package joelonsoftware is the library behind the joel command: the HTTP
// client, request shaping, and typed data models for Joel on Software.
//
// Primary source is the RSS 2.0 feed at https://www.joelonsoftware.com/feed/
// which is open with no key needed. The WordPress REST API is also supported
// for archive browsing.
package joelonsoftware

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultUserAgent identifies the client to the blog.
const DefaultUserAgent = "joel/dev (+https://github.com/tamnd/joelonsoftware-cli)"

// DefaultBaseURL is the canonical base URL of Joel on Software.
const DefaultBaseURL = "https://www.joelonsoftware.com"

// Config holds constructor parameters.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Retries   int
	Timeout   time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:   DefaultBaseURL,
		UserAgent: DefaultUserAgent,
		Rate:      200 * time.Millisecond,
		Retries:   3,
		Timeout:   30 * time.Second,
	}
}

// Client talks to joelonsoftware.com over HTTP.
type Client struct {
	baseURL   string
	http      *http.Client
	userAgent string
	rate      time.Duration
	retries   int
	last      time.Time
}

// NewClient returns a Client with the given config.
func NewClient(cfg Config) *Client {
	return &Client{
		baseURL:   strings.TrimRight(cfg.BaseURL, "/"),
		http:      &http.Client{Timeout: cfg.Timeout},
		userAgent: cfg.UserAgent,
		rate:      cfg.Rate,
		retries:   cfg.Retries,
	}
}

// ─── data types ──────────────────────────────────────────────────────────────

// Article is the record emitted for every command.
type Article struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Date    string `json:"date"`
	Excerpt string `json:"excerpt"`
	URL     string `json:"url"`
}

// ─── RSS feed ────────────────────────────────────────────────────────────────

type rssItem struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	PubDate string `xml:"pubDate"`
	Desc    string `xml:"description"`
}

type rssChannel struct {
	Items []rssItem `xml:"item"`
}

type rssFeed struct {
	Channel rssChannel `xml:"channel"`
}

// Latest fetches the RSS feed and returns up to limit articles.
func (c *Client) Latest(ctx context.Context, limit int) ([]Article, error) {
	body, err := c.get(ctx, c.baseURL+"/feed/")
	if err != nil {
		return nil, fmt.Errorf("fetch RSS: %w", err)
	}
	var feed rssFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("parse RSS: %w", err)
	}
	items := feed.Channel.Items
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	out := make([]Article, 0, len(items))
	for _, it := range items {
		out = append(out, rssItemToArticle(it))
	}
	return out, nil
}

// Search fetches the RSS feed and filters titles/descriptions by query.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Article, error) {
	body, err := c.get(ctx, c.baseURL+"/feed/")
	if err != nil {
		return nil, fmt.Errorf("fetch RSS: %w", err)
	}
	var feed rssFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, fmt.Errorf("parse RSS: %w", err)
	}
	q := strings.ToLower(query)
	var out []Article
	for _, it := range feed.Channel.Items {
		title := strings.ToLower(it.Title)
		desc := strings.ToLower(stripTags(it.Desc))
		if strings.Contains(title, q) || strings.Contains(desc, q) {
			out = append(out, rssItemToArticle(it))
		}
	}
	if limit > 0 && limit < len(out) {
		out = out[:limit]
	}
	return out, nil
}

func rssItemToArticle(it rssItem) Article {
	return Article{
		ID:      0,
		Title:   stripTags(it.Title),
		Date:    parsePubDate(it.PubDate),
		Excerpt: truncate(stripTags(it.Desc), 200),
		URL:     strings.TrimSpace(it.Link),
	}
}

func parsePubDate(s string) string {
	s = strings.TrimSpace(s)
	// RFC1123Z: Mon, 02 Jan 2006 15:04:05 -0700
	if t, err := time.Parse(time.RFC1123Z, s); err == nil {
		return t.UTC().Format("2006-01-02")
	}
	// RFC1123: Mon, 02 Jan 2006 15:04:05 MST
	if t, err := time.Parse(time.RFC1123, s); err == nil {
		return t.UTC().Format("2006-01-02")
	}
	return s
}

// ─── WordPress REST API ───────────────────────────────────────────────────────

type wpPost struct {
	ID    int `json:"id"`
	Title struct {
		Rendered string `json:"rendered"`
	} `json:"title"`
	Excerpt struct {
		Rendered string `json:"rendered"`
	} `json:"excerpt"`
	Date string `json:"date"`
	Link string `json:"link"`
}

// Archive fetches posts from the WP REST API, optionally filtered by year.
func (c *Client) Archive(ctx context.Context, year string, limit int) ([]Article, error) {
	if limit <= 0 {
		limit = 20
	}
	pageSize := limit
	if pageSize > 100 {
		pageSize = 100
	}

	var out []Article
	page := 1
	for len(out) < limit {
		u := fmt.Sprintf("%s/wp-json/wp/v2/posts?per_page=%d&page=%d&_fields=id,date,title,excerpt,link",
			c.baseURL, pageSize, page)
		body, err := c.get(ctx, u)
		if err != nil {
			if len(out) > 0 {
				break
			}
			return nil, fmt.Errorf("fetch WP posts: %w", err)
		}
		var posts []wpPost
		if err := json.Unmarshal(body, &posts); err != nil {
			return nil, fmt.Errorf("parse WP posts: %w", err)
		}
		if len(posts) == 0 {
			break
		}
		for _, p := range posts {
			if year != "" && !strings.HasPrefix(p.Date, year) {
				continue
			}
			out = append(out, wpPostToArticle(p))
			if len(out) >= limit {
				break
			}
		}
		if len(posts) < pageSize {
			break
		}
		page++
	}
	return out, nil
}

func wpPostToArticle(p wpPost) Article {
	date := p.Date
	if len(date) >= 10 {
		date = date[:10]
	}
	return Article{
		ID:      p.ID,
		Title:   stripTags(p.Title.Rendered),
		Date:    date,
		Excerpt: truncate(stripTags(p.Excerpt.Rendered), 200),
		URL:     p.Link,
	}
}

// ─── article fetcher ─────────────────────────────────────────────────────────

// Article fetches an article URL and returns the text content.
func (c *Client) Article(ctx context.Context, rawURL string) (string, error) {
	body, err := c.get(ctx, rawURL)
	if err != nil {
		return "", fmt.Errorf("fetch article: %w", err)
	}
	text := extractArticleText(string(body))
	return text, nil
}

// extractArticleText strips HTML and pulls readable text from article pages.
func extractArticleText(html string) string {
	// Remove script/style/noscript blocks entirely
	for _, tag := range []string{"script", "style", "noscript", "nav", "footer", "header"} {
		for {
			open := "<" + tag
			lo := indexCaseInsensitive(html, open)
			if lo == -1 {
				break
			}
			close := "</" + tag + ">"
			lc := indexCaseInsensitive(html, close)
			if lc == -1 {
				html = html[:lo]
				break
			}
			html = html[:lo] + html[lc+len(close):]
		}
	}
	text := stripTags(html)
	// Collapse runs of whitespace and blank lines
	lines := strings.Split(text, "\n")
	var out []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

func indexCaseInsensitive(s, sub string) int {
	sl := strings.ToLower(s)
	subl := strings.ToLower(sub)
	return strings.Index(sl, subl)
}

// ─── HTTP core ───────────────────────────────────────────────────────────────

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json, application/xml, text/html, */*")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.rate <= 0 {
		return
	}
	if wait := c.rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	out := b.String()
	out = strings.ReplaceAll(out, "&amp;", "&")
	out = strings.ReplaceAll(out, "&lt;", "<")
	out = strings.ReplaceAll(out, "&gt;", ">")
	out = strings.ReplaceAll(out, "&quot;", `"`)
	out = strings.ReplaceAll(out, "&#39;", "'")
	out = strings.ReplaceAll(out, "&apos;", "'")
	out = strings.ReplaceAll(out, "&nbsp;", " ")
	out = strings.TrimSpace(out)
	return out
}

func truncate(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.Join(strings.Fields(s), " ")
	if len([]rune(s)) <= n {
		return s
	}
	rs := []rune(s)
	return string(rs[:n-1]) + "..."
}
