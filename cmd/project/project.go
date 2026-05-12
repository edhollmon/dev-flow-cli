/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package project

import (
	"github.com/edhollmon/dev-flow-cli/store"
	"github.com/spf13/cobra"
)

func NewProjectCmd(s **store.Store) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage a teams projects",
		Long:  `Create and manage projects within a team namespace for organizing projects and repositories. You can add, remove, and list projects.`,
	}

	cmd.AddCommand(newAddProjectCmd(s))
	cmd.AddCommand(newListProjectCmd(s))
	cmd.AddCommand(newRemoveProjectCmd(s))

	return cmd
}
