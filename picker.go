package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type spriteInfo struct {
	Name     string `json:"name"`
	Selected bool   `json:"selected"`
}

func pickSprite() (string, error) {
	sprites, err := listSprites()
	if err != nil {
		return "", err
	}
	if len(sprites) == 0 {
		return "", fmt.Errorf("no sprites found — is the sprite CLI authenticated?")
	}
	if len(sprites) == 1 {
		return sprites[0].Name, nil
	}

	if isTerminal() {
		return pickSpriteTUI(sprites)
	}
	return pickSpriteDialog(sprites)
}

func listSprites() ([]spriteInfo, error) {
	out, err := exec.Command("sprite", "list", "--json").Output()
	if err != nil {
		return nil, fmt.Errorf("sprite list failed: %w", err)
	}
	var sprites []spriteInfo
	if err := json.Unmarshal(out, &sprites); err != nil {
		// Try line-by-line JSON (JSONL)
		var result []spriteInfo
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			var s spriteInfo
			if err := json.Unmarshal([]byte(line), &s); err == nil {
				result = append(result, s)
			}
		}
		if len(result) > 0 {
			return result, nil
		}
		return nil, fmt.Errorf("parsing sprite list: %w", err)
	}
	return sprites, nil
}

func isTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

// --- Native macOS dialog ---

func pickSpriteDialog(sprites []spriteInfo) (string, error) {
	names := make([]string, len(sprites))
	defaultName := sprites[0].Name
	for i, s := range sprites {
		names[i] = `"` + s.Name + `"`
		if s.Selected {
			defaultName = s.Name
		}
	}

	script := fmt.Sprintf(`
		var app = Application.currentApplication();
		app.includeStandardAdditions = true;
		var result = app.chooseFromList([%s], {
			withPrompt: "Send to which sprite?",
			defaultItems: ["%s"]
		});
		if (result === false) { ""; } else { result[0]; }
	`, strings.Join(names, ", "), defaultName)

	out, err := exec.Command("osascript", "-l", "JavaScript", "-e", script).Output()
	if err != nil {
		return "", fmt.Errorf("dialog cancelled")
	}
	chosen := strings.TrimSpace(string(out))
	if chosen == "" || chosen == "false" {
		return "", fmt.Errorf("no sprite selected")
	}
	return chosen, nil
}

// --- TUI picker ---

type model struct {
	sprites  []spriteInfo
	cursor   int
	chosen   string
	quitting bool
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.sprites)-1 {
				m.cursor++
			}
		case "enter":
			m.chosen = m.sprites[m.cursor].Name
			m.quitting = true
			return m, tea.Quit
		case "q", "esc", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	if m.quitting {
		return ""
	}
	var b strings.Builder
	b.WriteString("Send to which sprite?\n\n")
	for i, s := range m.sprites {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}
		b.WriteString(fmt.Sprintf("%s%s\n", cursor, s.Name))
	}
	b.WriteString("\n(↑/↓ to move, enter to select, esc to cancel)\n")
	return b.String()
}

func pickSpriteTUI(sprites []spriteInfo) (string, error) {
	initial := 0
	for i, s := range sprites {
		if s.Selected {
			initial = i
			break
		}
	}

	m := model{sprites: sprites, cursor: initial}
	p := tea.NewProgram(m)
	result, err := p.Run()
	if err != nil {
		return "", err
	}
	final := result.(model)
	if final.chosen == "" {
		return "", fmt.Errorf("no sprite selected")
	}
	return final.chosen, nil
}
