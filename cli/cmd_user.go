package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/alignmentforum-cli/alignmentforum"
)

func (a *App) userCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "user <slug>",
		Short: "Show a user profile by their slug",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			a.progressf("fetching user %q...", slug)
			user, err := a.client.User(cmd.Context(), slug)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render([]alignmentforum.User{user})
		},
	}
}
