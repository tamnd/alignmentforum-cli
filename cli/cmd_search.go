package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/alignmentforum-cli/alignmentforum"
)

func (a *App) searchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search <query>",
		Short: "Search posts by relevance",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			n := a.effectiveLimit(10)
			opts := alignmentforum.PostsOptions{
				View:   "magic",
				Limit:  n,
				Search: args[0],
			}
			a.progressf("searching for %q...", args[0])
			posts, err := a.client.Posts(cmd.Context(), opts)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(posts, len(posts))
		},
	}
}
