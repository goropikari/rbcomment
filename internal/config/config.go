package config

import (
	"errors"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type File struct {
	Mode            string   `yaml:"mode"`
	Tags            []string `yaml:"tags"`
	ContextLines    *int     `yaml:"context_lines"`
	ContextLinesAlt *int     `yaml:"context-lines"`
	Exclude         []string `yaml:"exclude"`
	ExcludeComments []string `yaml:"exclude_comments"`
}

func Load(path string) (File, error) {
	var c File

	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}

	if err := yaml.Unmarshal(b, &c); err != nil {
		return c, err
	}

	if c.ContextLines == nil {
		c.ContextLines = c.ContextLinesAlt
	}

	return c, nil
}

func Discover(explicit string) (File, error) {
	if explicit != "" {
		return Load(explicit)
	}

	for _, path := range []string{".rbcomment.yaml", userConfigPath()} {
		if path == "" {
			continue
		}

		c, err := Load(path)
		if err == nil {
			return c, nil
		}

		if !errors.Is(err, os.ErrNotExist) {
			return c, err
		}
	}

	return File{}, nil
}

func userConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	return home + string(os.PathSeparator) + ".rbcomment" + string(os.PathSeparator) + "config.yaml"
}

func Merge(base File, mode string, tags []string, context *int, exclude, excludeComments []string) File {
	if mode != "" {
		base.Mode = mode
	}

	if tags != nil {
		base.Tags = tags
	}

	if context != nil {
		base.ContextLines = context
	}

	if exclude != nil {
		base.Exclude = exclude
	}

	if excludeComments != nil {
		base.ExcludeComments = append(base.ExcludeComments, excludeComments...)
	}

	if base.Mode == "" {
		base.Mode = "all"
	}

	if len(base.Tags) == 0 {
		base.Tags = []string{"TODO", "FIXME", "NOTE"}
	}

	if base.ContextLines == nil {
		n := 3
		base.ContextLines = &n
	}

	if len(base.Exclude) == 0 {
		base.Exclude = []string{".git", "vendor"}
	}

	return base
}

func Normalize(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
