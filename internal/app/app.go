package app

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/goropikari/rbcomment/internal/config"
	"github.com/goropikari/rbcomment/internal/parser"
)

type Options struct {
	Mode, Config                   string
	Tags, Exclude, ExcludeComments []string
	ContextLines                   *int
	Strict                         bool
}

func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cmd := NewCommand(stdin, stdout, stderr)
	cmd.SetArgs(args)

	if err := cmd.Execute(); err != nil {
		if status, ok := err.(exitError); ok {
			return int(status)
		}

		fmt.Fprintln(stderr, err)

		return 2
	}

	return 0
}

func runPaths(args []string, stdin io.Reader, stdout, stderr io.Writer, opt Options) int {
	c, err := config.Discover(opt.Config)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	ctx := opt.ContextLines
	c = config.Merge(c, opt.Mode, opt.Tags, ctx, opt.Exclude, opt.ExcludeComments)

	paths := append([]string{}, args...)
	if len(args) == 0 || stdinHasData(stdin) {
		more, readErr := readPaths(stdin)
		if readErr != nil {
			fmt.Fprintln(stderr, readErr)
			return 2
		}

		paths = append(paths, more...)
	}

	if len(paths) == 0 {
		fmt.Fprintln(stderr, "no input paths")
		return 2
	}

	files, err := collectFiles(paths, c.Exclude)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	return extractFiles(files, c, opt.Strict, stdout, stderr)
}

func extractFiles(files []string, c config.File, strict bool, stdout, stderr io.Writer) int {
	enc := json.NewEncoder(stdout)
	p := parser.Parser{}

	for _, path := range files {
		source, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", path, err)

			if strict {
				return 1
			}

			continue
		}

		comments, parseErr := p.Parse(source, parser.Options{Path: path, Mode: c.Mode, Tags: c.Tags, ContextLines: *c.ContextLines, Exclude: c.ExcludeComments, Strict: strict})
		if parseErr != nil {
			fmt.Fprintf(stderr, "%s: %v\n", path, parseErr)

			if strict {
				return 1
			}

			continue
		}

		for _, comment := range comments {
			if err := enc.Encode(comment); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
		}
	}

	return 0
}

//nolint:cyclop // File collection combines input, traversal, exclusion, and deduplication rules.
func collectFiles(inputs, excludes []string) ([]string, error) {
	var result []string

	seen := map[string]bool{}

	for _, input := range inputs {
		info, err := os.Stat(input)
		if err != nil {
			return nil, err
		}

		if !info.IsDir() {
			if filepath.Ext(input) == ".rb" && !seen[input] {
				result = append(result, input)
				seen[input] = true
			}

			continue
		}

		err = filepath.Walk(input, func(path string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}

			if info.IsDir() && path != input && excludedDir(path, excludes) {
				return filepath.SkipDir
			}

			if !info.IsDir() && filepath.Ext(path) == ".rb" && !seen[path] {
				result = append(result, path)
				seen[path] = true
			}

			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}

func excludedDir(path string, excludes []string) bool {
	for _, value := range excludes {
		if value == "" {
			continue
		}

		if slices.Contains(strings.Split(filepath.Clean(path), string(os.PathSeparator)), value) {
			return true
		}

		if strings.HasSuffix(filepath.Clean(path), filepath.Clean(value)) {
			return true
		}
	}

	return false
}

func readPaths(r io.Reader) ([]string, error) {
	var result []string

	s := bufio.NewScanner(r)
	for s.Scan() {
		if strings.TrimSpace(s.Text()) != "" {
			result = append(result, strings.TrimSpace(s.Text()))
		}
	}

	return result, s.Err()
}

func stdinHasData(r io.Reader) bool {
	if f, ok := r.(*os.File); ok {
		info, err := f.Stat()
		return err == nil && info.Mode()&os.ModeCharDevice == 0
	}

	return true
}

func split(s string) []string {
	if s == "" {
		return nil
	}

	var out []string

	for v := range strings.SplitSeq(s, ",") {
		if strings.TrimSpace(v) != "" {
			out = append(out, strings.TrimSpace(v))
		}
	}

	return out
}

//nolint:cyclop // Diff CLI parsing and Git error handling are one public command boundary.
func runDiff(ref string, paths []string, stdout, stderr io.Writer, opt Options) int {
	cmdArgs := []string{"diff", "--no-color", "--unified=0", ref}
	if len(paths) > 0 {
		cmdArgs = append(cmdArgs, "--")
		cmdArgs = append(cmdArgs, paths...)
	}

	out, err := exec.Command("git", cmdArgs...).CombinedOutput()
	if err != nil {
		fmt.Fprintf(stderr, "git diff: %v\n%s", err, out)
		return 1
	}

	changed := parseChangedLines(string(out))
	if len(changed) == 0 {
		return 0
	}

	var files []string
	for path := range changed {
		files = append(files, path)
	}

	sort.Strings(files)

	c, err := config.Discover(opt.Config)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	c = config.Merge(c, opt.Mode, opt.Tags, opt.ContextLines, opt.Exclude, opt.ExcludeComments)

	return extractDiffFiles(files, changed, c, opt.Strict, stdout, stderr)
}

func extractDiffFiles(files []string, changed map[string]map[int]bool, c config.File, strict bool, stdout, stderr io.Writer) int {
	enc := json.NewEncoder(stdout)
	p := parser.Parser{}

	for _, path := range files {
		source, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		comments, err := p.Parse(source, parser.Options{Path: path, Mode: c.Mode, Tags: c.Tags, ContextLines: *c.ContextLines, Exclude: c.ExcludeComments, Strict: strict})
		if err != nil {
			fmt.Fprintln(stderr, err)

			if strict {
				return 1
			}

			continue
		}

		for _, comment := range comments {
			hit := false

			for line := comment.CommentStart; line <= comment.CommentEnd; line++ {
				if changed[path][line] {
					hit = true
				}
			}

			if hit {
				_ = enc.Encode(comment)
			}
		}
	}

	return 0
}

func parseChangedLines(diff string) map[string]map[int]bool {
	result := map[string]map[int]bool{}
	current := ""

	for line := range strings.SplitSeq(diff, "\n") {
		if value, ok := strings.CutPrefix(line, "+++ b/"); ok {
			current = value
			result[current] = map[int]bool{}

			continue
		}

		if !strings.HasPrefix(line, "@@") || current == "" {
			continue
		}

		for f := range strings.FieldsSeq(line) {
			if strings.HasPrefix(f, "+") && f != "+" {
				start, count := parseRange(strings.TrimPrefix(f, "+"))
				for n := start; n < start+count; n++ {
					result[current][n] = true
				}

				break
			}
		}
	}

	return result
}

func parseRange(v string) (int, int) {
	parts := strings.SplitN(v, ",", 2)
	start, _ := strconv.Atoi(parts[0])

	count := 1
	if len(parts) == 2 {
		count, _ = strconv.Atoi(parts[1])
	}

	return start, count
}
