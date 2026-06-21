package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var uppercaseFlag bool

func init() {
	rootCmd.AddCommand(listCmd)
	// Add a local flag to the list command
	// Usage: tasker list --upper or tasker list -u
	listCmd.Flags().BoolVarP(&uppercaseFlag, "upper", "u", false, "Display tasks in UPPERCASE")
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all your current tasks",
	Run: func(cmd *cobra.Command, args []string) {
		tasks = []string{"Buy milk", "Call mom", "Fix the CLI bug"}
		if len(tasks) == 0 {
			fmt.Println("Your task list is empty!")
			return
		}

		fmt.Println("Your Tasks:")
		for i, task := range tasks {
			displayTask := task
			if uppercaseFlag {
				//import "strings" // Ensure "strings" is in your imports at the top
				displayTask = strings.ToUpper(task)
			}
			fmt.Printf("%d. %s\n", i+1, displayTask)
		}
	},
}
