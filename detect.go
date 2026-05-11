package main

import (
	"regexp"
	"strings"
)

var markdownPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?m)^#{1,6}\s+\S`),        // headings
	regexp.MustCompile(`\*\*[^*]+\*\*`),            // bold
	regexp.MustCompile(`\[.+\]\(.+\)`),             // links
	regexp.MustCompile("(?m)^```"),                  // fenced code blocks
	regexp.MustCompile(`(?m)^[-*+]\s+\S`),          // unordered lists
	regexp.MustCompile(`(?m)^\d+\.\s+\S`),          // ordered lists
}

func detectTextFormat(text string) (ext string, description string) {
	// Check for markdown patterns — require at least 2 matches
	matches := 0
	for _, p := range markdownPatterns {
		if p.MatchString(text) {
			matches++
		}
	}
	if matches >= 2 {
		return ".md", "markdown"
	}

	// Check if it looks like HTML despite not having the clipboard HTML type
	trimmed := strings.TrimSpace(text)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "<!doctype") || strings.HasPrefix(lower, "<html") {
		return ".html", "HTML"
	}

	return ".txt", "text"
}
