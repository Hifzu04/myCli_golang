package main

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/chzyer/readline"
)

func main() {
	// 1. Configure Tab Completion (Auto-completer)
	// We define what words autocomplete when the user presses 'Tab'
	var completer = readline.NewPrefixCompleter(
		readline.PcItem("sayhello"),
		readline.PcItem("help"),
		readline.PcItem("exit"),
	)

	// 2. Configure the Readline Instance
	config := &readline.Config{
		Prompt:          "\033[32mtasker»\033[0m ",  // Green styled prompt
		HistoryFile:     "/tmp/readline_tasker.tmp", // Saves history across restarts
		AutoComplete:    completer,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
	}

	rl, err := readline.NewEx(config)
	if err != nil {
		log.Fatalf("Failed to initialize readline: %v", err)
	}
	defer rl.Close() // Ensure we clean up the terminal state when exiting

	fmt.Println("=== Interactive Shell Started ===")
	fmt.Println("Type 'sayhello', 'help', or 'exit'. Try pressing TAB for completion!")
	fmt.Println("----------------------------------")

	// 3. The Main Execution Loop
	for {
		// ReadLine blocks execution and waits for user input
		line, err := rl.Readline()
		if err != nil { // Handle Ctrl+C (Interrupt) or Ctrl+D (EOF)
			if err == readline.ErrInterrupt {
				if len(line) == 0 {
					break
				}
				continue
			} else if err == io.EOF {
				break
			}
			log.Printf("Error reading input: %v", err)
			break
		}

		// Clean up spacing whitespace
		command := strings.TrimSpace(line)
		if command == "" {
			continue
		}

		// 4. Command Router Switch Matrix
		switch command {
		case "exit":
			fmt.Println("Goodbye!")
			return

		case "help":
			fmt.Println("Available commands:")
			fmt.Println("  sayhello - Prints a warm greeting")
			fmt.Println("  help     - Shows this guide")
			fmt.Println("  exit     - Exits the shell")

		case "sayhello":
			fmt.Println("👋 Hello from the chzyer/readline shell context!")

		default:
			fmt.Printf("Unknown command: '%s'. Type 'help' for guidance.\n", command)
		}
	}
}
