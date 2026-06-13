package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func (a *App) articleCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "article <url>",
		Short: "Show full text of a Joel on Software article",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			a.progressf("fetching article...")
			text, err := a.client.Article(cmd.Context(), args[0])
			if err != nil {
				return mapFetchErr(err)
			}
			if text == "" {
				return codeError(exitNoData, nil)
			}
			_, _ = fmt.Println(text)
			return nil
		},
	}
	return cmd
}
