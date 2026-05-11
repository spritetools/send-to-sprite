package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ClipboardContent represents what was read from the clipboard.
type ClipboardContent struct {
	Data        []byte
	Extension   string // ".png", ".txt", ".html", ".md"
	Description string // "a screenshot", "text", "HTML", "markdown", "style.css"
	Filename    string // original filename for file refs, empty otherwise
}

func readClipboard() (*ClipboardContent, error) {
	types, err := clipboardTypes()
	if err != nil {
		return nil, fmt.Errorf("reading clipboard types: %w", err)
	}

	// Priority 1: file references
	if containsType(types, "public.file-url") {
		return readFileRef()
	}

	// Priority 2: images
	for _, t := range []string{"public.png", "public.tiff", "public.jpeg"} {
		if containsType(types, t) {
			return readImage()
		}
	}

	// Priority 3: HTML
	if containsType(types, "public.html") {
		return readHTML()
	}

	// Priority 4: plain text
	if containsType(types, "public.utf8-plain-text") {
		return readText()
	}

	return nil, fmt.Errorf("clipboard is empty or contains unsupported content")
}

func clipboardTypes() ([]string, error) {
	script := `
		var app = Application.currentApplication();
		app.includeStandardAdditions = true;
		var cb = app.theClipboard();
		ObjC.import('AppKit');
		var pb = $.NSPasteboard.generalPasteboard;
		var types = pb.types;
		var result = [];
		for (var i = 0; i < types.count; i++) {
			result.push(types.objectAtIndex(i).js);
		}
		result.join("\n");
	`
	out, err := exec.Command("osascript", "-l", "JavaScript", "-e", script).Output()
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n"), nil
}

func readImage() (*ClipboardContent, error) {
	tmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("sts-%d.png", time.Now().UnixNano()))
	err := exec.Command("pngpaste", tmpFile).Run()
	if err != nil {
		return nil, fmt.Errorf("pngpaste failed (is it installed? brew install pngpaste): %w", err)
	}
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		return nil, err
	}
	os.Remove(tmpFile)
	return &ClipboardContent{
		Data:        data,
		Extension:   ".png",
		Description: "a screenshot",
	}, nil
}

func readFileRef() (*ClipboardContent, error) {
	script := `
		ObjC.import('AppKit');
		var pb = $.NSPasteboard.generalPasteboard;
		var urls = pb.readObjectsForClassesOptionsCount(
			[$.NSURL], $(), undefined
		);
		if (urls && urls.count > 0) {
			urls.objectAtIndex(0).path.js;
		} else {
			"";
		}
	`
	out, err := exec.Command("osascript", "-l", "JavaScript", "-e", script).Output()
	if err != nil {
		return nil, fmt.Errorf("reading file reference: %w", err)
	}
	path := strings.TrimSpace(string(out))
	if path == "" {
		return nil, fmt.Errorf("no file URL found in clipboard")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file %s: %w", path, err)
	}
	name := filepath.Base(path)
	return &ClipboardContent{
		Data:        data,
		Extension:   filepath.Ext(name),
		Description: name,
		Filename:    name,
	}, nil
}

func readHTML() (*ClipboardContent, error) {
	script := `
		ObjC.import('AppKit');
		var pb = $.NSPasteboard.generalPasteboard;
		var html = pb.stringForType($.NSPasteboardTypeHTML);
		if (html) { html.js; } else { ""; }
	`
	out, err := exec.Command("osascript", "-l", "JavaScript", "-e", script).Output()
	if err != nil {
		return nil, fmt.Errorf("reading HTML from clipboard: %w", err)
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return readText()
	}
	return &ClipboardContent{
		Data:        []byte(text),
		Extension:   ".html",
		Description: "HTML",
	}, nil
}

func readText() (*ClipboardContent, error) {
	out, err := exec.Command("pbpaste").Output()
	if err != nil {
		return nil, fmt.Errorf("pbpaste failed: %w", err)
	}
	text := string(out)
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("clipboard is empty")
	}

	ext, desc := detectTextFormat(text)
	return &ClipboardContent{
		Data:        []byte(text),
		Extension:   ext,
		Description: desc,
	}, nil
}

func setClipboard(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func screenCapture() error {
	tmpFile := filepath.Join(os.TempDir(), fmt.Sprintf("sts-capture-%d.png", time.Now().UnixNano()))
	err := exec.Command("screencapture", "-i", tmpFile).Run()
	if err != nil {
		return err
	}
	// Check if user cancelled (file won't exist)
	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		return fmt.Errorf("capture cancelled")
	}
	// Copy the captured image to clipboard so readClipboard picks it up
	script := fmt.Sprintf(`
		ObjC.import('AppKit');
		var pb = $.NSPasteboard.generalPasteboard;
		var img = $.NSImage.alloc.initWithContentsOfFile('%s');
		pb.clearContents;
		pb.writeObjects([img]);
	`, tmpFile)
	err = exec.Command("osascript", "-l", "JavaScript", "-e", script).Run()
	os.Remove(tmpFile)
	return err
}

func containsType(types []string, target string) bool {
	for _, t := range types {
		if t == target {
			return true
		}
	}
	return false
}
