package joelonsoftware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tamnd/joelonsoftware-cli/joelonsoftware"
)

const sampleRSS = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Joel on Software</title>
    <item>
      <title>The Duct Tape Programmer</title>
      <link>https://www.joelonsoftware.com/2009/09/23/the-duct-tape-programmer/</link>
      <pubDate>Wed, 23 Sep 2009 12:00:00 +0000</pubDate>
      <description>&lt;p&gt;Jamie Zawinski is a duct tape programmer.&lt;/p&gt;</description>
    </item>
    <item>
      <title>Strategy Letter V</title>
      <link>https://www.joelonsoftware.com/2002/06/12/strategy-letter-v/</link>
      <pubDate>Wed, 12 Jun 2002 12:00:00 +0000</pubDate>
      <description>&lt;p&gt;Smart companies try to commoditize their products&#39; complements.&lt;/p&gt;</description>
    </item>
  </channel>
</rss>`

func newTestClient(ts *httptest.Server) *joelonsoftware.Client {
	cfg := joelonsoftware.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return joelonsoftware.NewClient(cfg)
}

func TestLatest(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/feed/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(sampleRSS))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	articles, err := c.Latest(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 2 {
		t.Fatalf("got %d articles, want 2", len(articles))
	}
	if articles[0].Title != "The Duct Tape Programmer" {
		t.Errorf("title = %q", articles[0].Title)
	}
	if articles[0].Date != "2009-09-23" {
		t.Errorf("date = %q, want 2009-09-23", articles[0].Date)
	}
	if articles[0].ID != 0 {
		t.Errorf("id = %d, want 0 for RSS source", articles[0].ID)
	}
}

func TestLatestLimit(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(sampleRSS))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	articles, err := c.Latest(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 {
		t.Fatalf("got %d articles, want 1", len(articles))
	}
}

func TestSearch(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(sampleRSS))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	articles, err := c.Search(context.Background(), "strategy", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 1 {
		t.Fatalf("got %d articles, want 1", len(articles))
	}
	if articles[0].Title != "Strategy Letter V" {
		t.Errorf("title = %q", articles[0].Title)
	}
}

func TestSearchNoResults(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(sampleRSS))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	articles, err := c.Search(context.Background(), "xyznotfound", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) != 0 {
		t.Fatalf("got %d articles, want 0", len(articles))
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(sampleRSS))
	}))
	defer ts.Close()

	cfg := joelonsoftware.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := joelonsoftware.NewClient(cfg)

	articles, err := c.Latest(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if len(articles) != 2 {
		t.Errorf("got %d articles after retries", len(articles))
	}
}

func TestUserAgent(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(sampleRSS))
	}))
	defer ts.Close()

	c := newTestClient(ts)
	if _, err := c.Latest(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
}
