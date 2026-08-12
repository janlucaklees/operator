package testview

import (
	"fmt"
	"os"
	"os/exec"

	"operator/internal/ui"
)

func Run() {
	cmd := exec.Command(os.Args[0], "test")

	if _, err := ui.Run(cmd); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
