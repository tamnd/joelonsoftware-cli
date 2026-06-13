package cli

import "github.com/spf13/cobra"

func (a *App) archiveCmd() *cobra.Command {
	var year string
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Browse archived articles by year",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching archive...")
			articles, err := a.client.Archive(cmd.Context(), year, n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(articles, len(articles))
		},
	}
	cmd.Flags().StringVar(&year, "year", "", "filter by year (e.g. 2020)")
	return cmd
}
