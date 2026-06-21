# Tasker CLI 🚀

A fast, modular, and lightweight Command Line Interface (CLI) Todo application built in Go using the industry-standard **Cobra** framework.

This project demonstrates:

* Command-based CLI architecture
* Cobra command trees
* Positional argument handling
* Local and persistent flags
* Multi-file Go project organization
* CLI application development best practices

---

# 📖 What is Cobra?

**Cobra** is the most popular CLI framework in Go, created by the team behind Kubernetes.

Many well-known tools are built using Cobra:

* Kubernetes (`kubectl`)
* Hugo
* GitHub CLI (`gh`)
* Docker CLI components

Cobra helps developers build professional command-line applications by providing:

* Command routing
* Argument validation
* Flag parsing
* Automatic help generation
* Shell completion support
* Command hierarchies

Without Cobra, developers would need to manually parse:

```bash
os.Args
```

and implement validation, help menus, and flag handling themselves.

Cobra automates all of that.

---

# 🏗️ How Cobra Works

Cobra follows a hierarchical command structure:

```text
APPNAME COMMAND [ARGUMENTS] [FLAGS]
```

Example:

```bash
tasker add "Buy milk"
```

Breakdown:

```text
tasker  -> Root Command
add     -> Subcommand
Buy milk-> Argument
```

Another example:

```bash
tasker list --upper
```

Breakdown:

```text
tasker  -> Root Command
list    -> Subcommand
--upper -> Flag
```

---

# 🌳 Cobra Command Tree

Every Cobra application starts with a **Root Command**.

```text
tasker
│
├── add
│
└── list
```

Internally:

```go
rootCmd.AddCommand(addCmd)
rootCmd.AddCommand(listCmd)
```

This creates the command tree.

When the user executes:

```bash
tasker add "Study Go"
```

Cobra:

1. Starts at `rootCmd`
2. Finds child command `add`
3. Executes `addCmd.Run()`

---

# 📘 Cobra Core Concepts

## 1. Commands (Verbs)

Commands define actions.

Examples:

```bash
tasker add
tasker list
tasker delete
tasker update
```

In Cobra:

```go
var addCmd = &cobra.Command{
    Use:   "add",
    Short: "Add a task",
}
```

---

## 2. Arguments (Nouns)

Arguments are data passed to commands.

Example:

```bash
tasker add "Buy milk"
```

Here:

```text
"Buy milk"
```

is the argument.

Cobra validates arguments using:

```go
cobra.MinimumNArgs(1)
cobra.ExactArgs(1)
cobra.MaximumNArgs(2)
```

Example:

```go
Args: cobra.MinimumNArgs(1)
```

Meaning:

```text
At least one argument must be provided.
```

If not:

```bash
tasker add
```

Cobra automatically returns an error.

---

## 3. Flags (Adjectives)

Flags modify command behavior.

Example:

```bash
tasker list --upper
```

The command is still:

```bash
list
```

but the flag changes how output is displayed.

### Local Flags

Available only on a specific command.

```go
listCmd.Flags().BoolVarP(
    &uppercaseFlag,
    "upper",
    "u",
    false,
    "Display tasks in uppercase",
)
```

Usage:

```bash
tasker list --upper
tasker list -u
```

---

### Persistent Flags

Available on a command and all its child commands.

Example:

```go
rootCmd.PersistentFlags().Bool("verbose", false, "Enable verbose mode")
```

Then:

```bash
tasker add --verbose
tasker list --verbose
```

both work.

---

# 📂 Project Structure

```text
tasker/
├── go.mod
├── go.sum
├── main.go
├── add.go
└── list.go
```

### File Responsibilities

| File    | Purpose                                 |
| ------- | --------------------------------------- |
| main.go | Root command and application entrypoint |
| add.go  | Add task command                        |
| list.go | List task command and flags             |
| go.mod  | Module definition                       |
| go.sum  | Dependency checksums                    |

---

# 🚀 Installation

## Step 1: Create Project

```bash
mkdir tasker
cd tasker
go mod init tasker
```

---

## Step 2: Install Cobra

```bash
go get github.com/spf13/cobra@v1.8.0
```

---

# 💻 Source Code

## main.go

```go
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "tasker",
	Short: "Tasker is a CLI tool to manage your daily tasks",
	Long:  `A fast, elegant, and highly structured Todo list manager built in Go using Cobra.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to Tasker! Run 'tasker --help' to review available terminal workflows.")
	},
}

var tasks []string

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
```

---

## add.go

```go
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
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		task := args[0]
		tasks = append(tasks, task)

		fmt.Printf("Added task: \"%s\"\n", task)
	},
}
```

---

## list.go

```go
package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var uppercaseFlag bool

func init() {
	rootCmd.AddCommand(listCmd)

	listCmd.Flags().BoolVarP(
		&uppercaseFlag,
		"upper",
		"u",
		false,
		"Display tasks in UPPERCASE format",
	)
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all your current tasks",
	Run: func(cmd *cobra.Command, args []string) {

		if len(tasks) == 0 {
			tasks = []string{
				"Buy milk",
				"Call mom",
				"Fix the CLI execution bug",
			}
		}

		fmt.Println("Your Tasks:")

		for i, task := range tasks {
			displayTask := task

			if uppercaseFlag {
				displayTask = strings.ToUpper(task)
			}

			fmt.Printf("%d. %s\n", i+1, displayTask)
		}
	},
}
```

---

# ⚠️ Multi-File Go Compilation Rule

This project spans multiple files under the same package.

Do NOT run:

```bash
go run main.go
```

because Go only compiles that single file.

You will get errors like:

```text
undefined: addCmd
undefined: listCmd
```

Instead run:

```bash
go run .
```

The dot tells Go:

```text
Compile every file in the current package.
```

---

# 🛠️ Usage Examples

## Add a Task

```bash
go run . add "Review engineering architecture doc"
```

Output:

```text
Added task: "Review engineering architecture doc"
```

---

## List Tasks

```bash
go run . list
```

Output:

```text
Your Tasks:
1. Buy milk
2. Call mom
3. Fix the CLI execution bug
```

---

## List Tasks in Uppercase

```bash
go run . list --upper
```

or

```bash
go run . list -u
```

Output:

```text
Your Tasks:
1. BUY MILK
2. CALL MOM
3. FIX THE CLI EXECUTION BUG
```

---

# 🔨 Build Executable

Build a standalone binary:

```bash
go build -o tasker .
```

Run it:

```bash
./tasker add "Write documentation"
```

---

# 🌎 Install Globally

Install into:

```text
$GOPATH/bin
```

using:

```bash
go install .
```

Now the command is available anywhere:

```bash
tasker add "Learn Cobra"
tasker list
tasker list --upper
```

---

# 🤖 Automatic Help System

One of Cobra's strongest features is automatic documentation generation.

Cobra uses:

```go
Use
Short
Long
Flags
```

to generate help menus automatically.

---

## Root Help

```bash
tasker --help
```

Example:

```text
Tasker is a CLI tool to manage your daily tasks

Usage:
  tasker [command]

Available Commands:
  add
  list
  help
```

---

## Command Help

```bash
tasker add --help
```

Shows:

```text
Add a new task to your list
```

and argument requirements.

---

## Flag Help

```bash
tasker list --help
```

Shows:

```text
Flags:
  -u, --upper   Display tasks in UPPERCASE format
```

---

# 🎯 Key Cobra APIs Used

```go
rootCmd.AddCommand()
```

Attach subcommands.

```go
cobra.MinimumNArgs(1)
```

Validate arguments.

```go
Flags().BoolVarP()
```

Create boolean flags with shorthand aliases.

```go
rootCmd.Execute()
```

Start Cobra's command parser and router.

---

# 📚 What This Project Teaches

* Go CLI development
* Cobra fundamentals
* Command trees
* Argument validation
* Flag handling
* Multi-file Go applications
* Automatic help generation
* Production-style project organization

This project serves as an excellent beginner-to-intermediate introduction to building real-world CLI applications in Go using Cobra.
