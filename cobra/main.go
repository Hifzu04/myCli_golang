package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "tasker",
	Short: "Tasker is a CLI tool to manage your daily tasks",
	Long:  `A fast and simple Todo list manager built in Go using Cobra.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to Tasker! Use 'tasker --help' to see available commands.")
	},
}

// // Tasks will be stored in memory for this simple example
var tasks []string

func main() {

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
