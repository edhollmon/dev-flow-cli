package cmd

import (
	"os"

	"github.com/edhollmon/dev-flow-cli/cmd/project"
	"github.com/edhollmon/dev-flow-cli/cmd/team"
	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

type App struct {
	Store *store.Store
}

func NewRootCmd() *cobra.Command {
	app := &App{}

	cmd := &cobra.Command{
		Use:   "flow",
		Short: "A CLI tool for managing development teams and their projects, built with Go and Cobra.",
		Long:  `flow is a command-line tool for organizing and tracking your development teams and their associated projects and repositories. It supports managing multiple teams, setting a default working context, and tracking per-team project health — all from the terminal. State is persisted locally so your configuration carries across sessions. Built with Go and Cobra, following patterns common in tools like kubectl and the GitHub CLI.`,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.Load()
			if err != nil {
				return err
			}
			app.Store = s
			return nil
		},
	}

	cmd.AddCommand(team.NewTeamCmd(&app.Store))
	cmd.AddCommand(project.NewProjectCmd(&app.Store))
	return cmd
}

func Execute() {
	err := NewRootCmd().Execute()
	if err != nil {
		os.Exit(1)
	}
}
