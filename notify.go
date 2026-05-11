package main

import (
	"os/exec"
)

func notify(title, message string) {
	script := `display notification "` + message + `" with title "` + title + `"`
	_ = exec.Command("osascript", "-e", script).Run()
}
