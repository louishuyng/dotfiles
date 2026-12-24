package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func askTasks(platform string) (string, error) {
	if !isTerminal() {
		return "", errors.New("No terminal: pass --tasks ID,ID and --dry-run or --yes.")
	}
	available := tasksFor(platform)
	fmt.Printf("\n  DOTFILES / %s\n\n  [INFO] 1. Select  /  2. Review  /  3. Apply\n", platform)
	for i, task := range available {
		fmt.Printf("  %2d. %s | %s\n", i+1, task.id, task.label)
	}
	fmt.Print("\n  Enter numbers separated by spaces (recommended: 1 2 3 4 5).\n")
	answer, err := ask("Selection (empty cancels): ")
	if err != nil {
		return "", exitCode(130)
	}
	numbers := strings.Fields(answer)
	if len(numbers) == 0 {
		return "", exitCode(0)
	}
	ids := make([]string, len(numbers))
	for i, text := range numbers {
		number, err := strconv.Atoi(text)
		if err != nil || number < 1 || number > len(available) {
			return "", fmt.Errorf("Invalid selection: %s", text)
		}
		ids[i] = available[number-1].id
	}
	return strings.Join(ids, ","), nil
}

func confirm(question string) bool {
	answer, _ := ask(question + " [y/N] ")
	return answer == "y" || answer == "Y" || answer == "yes"
}

// ask reads one line, a byte at a time so nothing meant for a later command is taken.
func ask(prompt string) (string, error) {
	fmt.Print("  " + prompt)
	var line []byte
	char := make([]byte, 1)
	for {
		if _, err := os.Stdin.Read(char); err != nil {
			if err == io.EOF && len(line) > 0 {
				return string(line), nil
			}
			return "", err
		}
		if char[0] == '\n' {
			return strings.TrimSpace(string(line)), nil
		}
		line = append(line, char[0])
	}
}
