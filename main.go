package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	capture := flag.Bool("capture", false, "trigger screen capture before sending")
	flag.Parse()

	if *capture {
		if err := screenCapture(); err != nil {
			fatal("screen capture failed: %v", err)
		}
	}

	content, err := readClipboard()
	if err != nil {
		fatal("failed to read clipboard: %v", err)
	}

	sprite, err := pickSprite()
	if err != nil {
		fatal("failed to pick sprite: %v", err)
	}

	remotePath, err := upload(sprite, content)
	if err != nil {
		fatal("upload failed: %v", err)
	}

	prompt := fmt.Sprintf("I uploaded %s to %s.", content.Description, remotePath)
	if err := setClipboard(prompt); err != nil {
		fatal("failed to set clipboard: %v", err)
	}

	notify(fmt.Sprintf("Sent to %s", sprite), "Prompt copied to clipboard")
	fmt.Println(prompt)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
