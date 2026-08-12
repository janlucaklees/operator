package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

var streamStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("245")).
	PaddingLeft(2)

const windowLines = 10

var isTTY = func() bool {
	fi, err := os.Stdout.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice != 0)
}()

// Step prints a colored operator step label. Bold cyan on TTY, plain text otherwise.
func Step(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if isTTY {
		fmt.Printf("\033[1;36m▶ %s\033[0m\n", msg)
	} else {
		fmt.Printf("▶ %s\n", msg)
	}
}
