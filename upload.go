package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func upload(sprite string, content *ClipboardContent) (string, error) {
	ts := time.Now().Format("20060102-150405")

	var remoteFilename string
	if content.Filename != "" {
		remoteFilename = fmt.Sprintf("%s-%s", ts, content.Filename)
	} else {
		remoteFilename = ts + content.Extension
	}
	remotePath := filepath.Join("/tmp/send-to-sprite", remoteFilename)

	// Write content to a local temp file
	tmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("sts-upload-%d%s", time.Now().UnixNano(), content.Extension))
	if err := os.WriteFile(tmpFile, content.Data, 0644); err != nil {
		return "", fmt.Errorf("writing temp file: %w", err)
	}
	defer os.Remove(tmpFile)

	// Upload via sprite exec --file
	fileArg := fmt.Sprintf("%s:%s", tmpFile, remotePath)
	cmd := exec.Command("sprite", "exec", "-s", sprite, "--file", fileArg, "--", "mkdir", "-p", "/tmp/send-to-sprite")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("sprite exec failed: %w", err)
	}

	return remotePath, nil
}
