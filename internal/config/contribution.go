package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/pelletier/go-toml/v2"
)

// MaxContributionLimit is the largest ceiling accepted in a file or on the CLI.
const MaxContributionLimit = 1_000_000

// ContributionTargets reads the optional user policy once per push invocation.
// Never let a checkout supply its own publication limits.
func ContributionTargets(getenv func(string) string, home string) (map[int][]int, error) {
	dir := userDir(getenv, home)
	if dir == "" {
		return nil, nil
	}
	if !filepath.IsAbs(dir) {
		return nil, errors.New("contributions.toml requires an absolute XDG_CONFIG_HOME or home directory")
	}
	path := filepath.Join(dir, "contributions.toml")
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	sets, err := decodeTargets(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return sets, nil
}

func decodeTargets(raw []byte) (map[int][]int, error) {
	var file struct {
		Years map[string][]struct {
			Set []int `toml:"set"`
		} `toml:"contribution"`
	}
	if err := toml.NewDecoder(bytes.NewReader(raw)).DisallowUnknownFields().Decode(&file); err != nil {
		return nil, err
	}
	sets := make(map[int][]int, len(file.Years))
	for key, entries := range file.Years {
		year, err := strconv.Atoi(key)
		if err != nil || len(key) != 4 || year < 1970 {
			return nil, fmt.Errorf("invalid contribution year %q, expected 1970..9999", key)
		}
		if len(entries) != 1 || len(entries[0].Set) == 0 {
			return nil, fmt.Errorf("expected one [[contribution.%s]] with a nonempty set", key)
		}
		last := 0
		for _, n := range entries[0].Set {
			if n <= last || n > MaxContributionLimit {
				return nil, fmt.Errorf("contribution.%s.set must increase strictly within 1..%d", key, MaxContributionLimit)
			}
			last = n
		}
		sets[year] = entries[0].Set
	}
	return sets, nil
}
