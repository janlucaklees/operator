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
	Format           [][]string        `yaml:"format"`
	Check            [][]string        `yaml:"check"`
	LintCycles       int               `yaml:"lint_cycles"`
	ReviewCycles     int               `yaml:"review_cycles"`
	ClassifyAttempts int               `yaml:"classify_attempts"`
	Commands         map[string]Target `yaml:"-"`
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

func parseCommandList(v interface{}) (Target, bool) {
	outer, ok := v.([]interface{})
	if !ok {
		return Target{}, false
	}
	var cmds [][]string
	for _, item := range outer {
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
		inner, ok := m[strconv.Itoa(k)].([]interface{})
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
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}

	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	cfg.Commands = make(map[string]Target)
	for k, v := range raw {
		if t, ok := parseCommandMap(v); ok {
			cfg.Commands[k] = t
		} else if t, ok := parseCommandList(v); ok {
			cfg.Commands[k] = t
		}
	}

	if len(cfg.Format) == 0 || len(cfg.Check) == 0 {
		return nil, fmt.Errorf("%s must set both \"format\" and \"check\" commands", path)
	}
	for _, cmd := range cfg.Format {
		if len(cmd) == 0 {
			return nil, fmt.Errorf("%s has an empty command in \"format\"", path)
		}
	}
	for _, cmd := range cfg.Check {
		if len(cmd) == 0 {
			return nil, fmt.Errorf("%s has an empty command in \"check\"", path)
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
