package ticket

import (
	"crypto/rand"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Meta struct {
	Status    string `yaml:"status"`
	SessionID string `yaml:"session-id"`
}

// NewSessionID generates a random UUID v4 suitable for passing to claude --session-id.
func NewSessionID() string {
	var b [16]byte
	rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// AddInitialMeta prepends status: Open frontmatter to a ticket file that has none.
func AddInitialMeta(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if strings.HasPrefix(string(data), "---\n") {
		return nil
	}
	return os.WriteFile(path, []byte("---\nstatus: Open\nsession-id: \"\"\n---\n\n"+string(data)), 0644)
}

// ReadMeta parses the YAML frontmatter from a ticket file.
func ReadMeta(path string) (Meta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Meta{}, err
	}
	fm, _, ok := splitFrontmatter(string(data))
	if !ok {
		return Meta{Status: "Open"}, nil
	}
	var m Meta
	if err := yaml.Unmarshal([]byte(fm), &m); err != nil {
		return Meta{}, err
	}
	return m, nil
}

// UpdateMeta reads a ticket, passes its metadata to fn for mutation, then writes it back.
func UpdateMeta(path string, fn func(*Meta)) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fm, body, ok := splitFrontmatter(string(data))

	var m Meta
	if ok {
		if err := yaml.Unmarshal([]byte(fm), &m); err != nil {
			return err
		}
	}
	fn(&m)

	fmBytes, err := yaml.Marshal(&m)
	if err != nil {
		return err
	}
	return os.WriteFile(path, []byte("---\n"+string(fmBytes)+"---\n"+body), 0644)
}

// splitFrontmatter splits "---\n<fm>\n---\n<body>" into (fm, body, true), or ("", content, false).
func splitFrontmatter(content string) (string, string, bool) {
	if !strings.HasPrefix(content, "---\n") {
		return "", content, false
	}
	rest := content[4:]
	end := strings.Index(rest, "\n---\n")
	if end == -1 {
		return "", content, false
	}
	return rest[:end], rest[end+5:], true
}
