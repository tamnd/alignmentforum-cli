package cli

import (
	"time"

	"github.com/spf13/cobra"
	"github.com/tamnd/alignmentforum-cli/alignmentforum"
)

func (a *App) postsCmd(name, short, view string, defaultLimit int, withDays bool) *cobra.Command {
	var days int
	cmd := &cobra.Command{
		Use:   name,
		Short: short,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(defaultLimit)
			opts := alignmentforum.PostsOptions{
				View:  view,
				Limit: n,
			}
			if withDays && days > 0 {
				cutoff := time.Now().AddDate(0, 0, -days)
				opts.After = cutoff.UTC().Format("2006-01-02")
			}
			a.progressf("fetching %d %s posts...", n, name)
			posts, err := a.client.Posts(cmd.Context(), opts)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(posts, len(posts))
		},
	}
	if withDays {
		cmd.Flags().IntVar(&days, "days", 30, "look-back window in days")
	}
	return cmd
}
