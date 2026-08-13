package config

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed operatorrc.sample.yaml
var SampleYAML string

var ErrNotFound = errors.New("no operatorrc.yaml found")

var configFileNames = []string{"operatorrc.yaml", "operatorrc.yml"}

const defaultCycles = 3

type Target struct {
	Cmds       [][]string
	Keys       []int // original YAML keys; only populated for Sequential targets
	Sequential bool
}

type Config struct {
	Path             string
	Format           [][]string
	Check            [][]string
	LintCycles       int
	ReviewCycles     int
	ClassifyAttempts int
	Commands         map[string]Target
}

func Load() (*Config, error) {
	if path := findConfigInCwd(); path != "" {
		return readConfig(path)
	}
	if path := findConfigInGitRoot(); path != "" {
		return readConfig(path)
	}
	return nil, ErrNotFound
}

// LoadDir loads a config from an explicit directory (does not search cwd or git root).
func LoadDir(dir string) (*Config, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for _, name := range configFileNames {
		p := filepath.Join(abs, name)
		if _, err := os.Stat(p); err == nil {
			return readConfig(p)
		}
	}
	return nil, fmt.Errorf("%w in %s", ErrNotFound, abs)
}

func parseCommandList(v interface{}) (Target, bool) {
	outer, ok := v.([]interface{})
	if !ok {
		return Target{}, false
	}
	var cmds [][]string
	for _, item := range outer {
		if str, ok := item.(string); ok {
			cmds = append(cmds, []string{str})
			continue
		}
		inner, ok := item.([]interface{})
		if !ok {
			return Target{}, false
		}
		var cmd []string
		for _, s := range inner {
			str, ok := s.(string)
			if !ok {
				return Target{}, false
			}
			cmd = append(cmd, str)
		}
		cmds = append(cmds, cmd)
	}
	return Target{Cmds: cmds, Sequential: false}, true
}

func parseCommandMap(v interface{}) (Target, bool) {
	// yaml.v3 decodes integer-keyed YAML maps as map[interface{}]interface{}.
	// Normalise to map[string]interface{} first.
	var m map[string]interface{}
	switch raw := v.(type) {
	case map[string]interface{}:
		m = raw
	case map[interface{}]interface{}:
		m = make(map[string]interface{}, len(raw))
		for k, val := range raw {
			m[fmt.Sprintf("%v", k)] = val
		}
	default:
		return Target{}, false
	}

	keys := make([]int, 0, len(m))
	for k := range m {
		n, err := strconv.Atoi(k)
		if err != nil {
			return Target{}, false
		}
		keys = append(keys, n)
	}
	sort.Ints(keys)

	var cmds [][]string
	for _, k := range keys {
		val := m[strconv.Itoa(k)]
		if str, ok := val.(string); ok {
			cmds = append(cmds, []string{str})
			continue
		}
		inner, ok := val.([]interface{})
		if !ok {
			return Target{}, false
		}
		var cmd []string
		for _, s := range inner {
			str, ok := s.(string)
			if !ok {
				return Target{}, false
			}
			cmd = append(cmd, str)
		}
		cmds = append(cmds, cmd)
	}
	return Target{Cmds: cmds, Keys: keys, Sequential: true}, true
}

func findConfigInCwd() string {
	for _, name := range configFileNames {
		if _, err := os.Stat(name); err == nil {
			return name
		}
	}
	return ""
}

func findConfigInGitRoot() string {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return ""
	}
	root := strings.TrimSpace(string(out))
	for _, name := range configFileNames {
		p := filepath.Join(root, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func readConfig(path string) (*Config, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}

	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", abs, err)
	}

	cfg := Config{Path: abs}

	if v, ok := raw["lint_cycles"].(int); ok {
		cfg.LintCycles = v
	}
	if v, ok := raw["review_cycles"].(int); ok {
		cfg.ReviewCycles = v
	}
	if v, ok := raw["classify_attempts"].(int); ok {
		cfg.ClassifyAttempts = v
	}

	cfg.Commands = make(map[string]Target)
	for k, v := range raw {
		if t, ok := parseCommandMap(v); ok {
			cfg.Commands[k] = t
		} else if t, ok := parseCommandList(v); ok {
			cfg.Commands[k] = t
		}
	}
	if t, ok := cfg.Commands["format"]; ok {
		cfg.Format = t.Cmds
	}
	if t, ok := cfg.Commands["check"]; ok {
		cfg.Check = t.Cmds
	}

	if len(cfg.Format) == 0 || len(cfg.Check) == 0 {
		return nil, fmt.Errorf("%s must set both \"format\" and \"check\" commands", abs)
	}
	for _, cmd := range cfg.Format {
		if len(cmd) == 0 {
			return nil, fmt.Errorf("%s has an empty command in \"format\"", abs)
		}
	}
	for _, cmd := range cfg.Check {
		if len(cmd) == 0 {
			return nil, fmt.Errorf("%s has an empty command in \"check\"", abs)
		}
	}

	if cfg.LintCycles == 0 {
		cfg.LintCycles = defaultCycles
	}
	if cfg.ReviewCycles == 0 {
		cfg.ReviewCycles = defaultCycles
	}
	if cfg.ClassifyAttempts == 0 {
		cfg.ClassifyAttempts = defaultCycles
	}

	return &cfg, nil
}
