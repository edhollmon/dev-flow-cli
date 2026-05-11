package cmd

import (
	"os"

	"github.com/edhollmon/dev-flow-cli/cmd/team"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "flow",
	Short: "A CLI tool for managing development teams and their projects, built with Go and Cobra.",
	Long:  `flow is a command-line tool for organizing and tracking your development teams and their associated projects and repositories. It supports managing multiple teams, setting a default working context, and tracking per-team project health — all from the terminal. State is persisted locally so your configuration carries across sessions. Built with Go and Cobra, following patterns common in tools like kubectl and the GitHub CLI.`,
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(team.TeamCmd)
}
