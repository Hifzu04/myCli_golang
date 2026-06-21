package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(addCmd)
}

var addCmd = &cobra.Command{
	Use:   "add [task]",
	Short: "Add a new task to your list",
	Args:  cobra.MinimumNArgs(1), // Ensures the user provides at least one argument
	Run: func(cmd *cobra.Command, args []string) {
		// args[0] will be the task string the user typed
		task := args[0]
		tasks = append(tasks, task)
		fmt.Printf("Added task: \"%s\"\n", task)
	},
}
