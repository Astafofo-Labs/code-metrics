package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type metrics struct {
	files    int
	lines    int
	blank    int
	code     int
	comment  int
}

type commentStyle struct {
	line  string
	block bool
}

var styles = map[string]commentStyle{
	".c": {"//", true}, ".h": {"//", true}, ".cc": {"//", true}, ".cpp": {"//", true},
	".hpp": {"//", true}, ".cs": {"//", true}, ".go": {"//", true}, ".java": {"//", true},
	".js": {"//", true}, ".jsx": {"//", true}, ".ts": {"//", true}, ".tsx": {"//", true},
	".rs": {"//", true}, ".swift": {"//", true}, ".kt": {"//", true}, ".scala": {"//", true},
	".py": {"#", false}, ".rb": {"#", false}, ".sh": {"#", false}, ".bash": {"#", false},
	".yml": {"#", false}, ".yaml": {"#", false}, ".toml": {"#", false}, ".r": {"#", false},
	".sql": {"--", true}, ".lua": {"--", true},
}

func main() {
	flags := flag.NewFlagSet("code-metrics", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	root := flags.String("root", ".", "directory tree to summarize")
	ignore := flags.String("ignore", ".git,vendor,node_modules,build,dist,target", "comma-separated directory names to skip")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage: code-metrics [--root DIR] [--ignore NAME,NAME,...]")
		flags.PrintDefaults()
	}
	if err := flags.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		os.Exit(2)
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "code-metrics: unexpected positional arguments")
		flags.Usage()
		os.Exit(2)
	}
	info, err := os.Stat(*root)
	if err != nil || !info.IsDir() {
		if err == nil {
			err = errors.New("root is not a directory")
		}
		fmt.Fprintf(os.Stderr, "code-metrics: %v\n", err)
		os.Exit(1)
	}

	ignored := make(map[string]bool)
	for _, name := range strings.Split(*ignore, ",") {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			ignored[trimmed] = true
		}
	}
	byExtension := make(map[string]*metrics)
	var total metrics
	var walkErrors []string
	err = filepath.WalkDir(*root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			walkErrors = append(walkErrors, fmt.Sprintf("%s: %v", path, walkErr))
			return nil
		}
		if entry.IsDir() {
			if path != *root && ignored[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		extension := strings.ToLower(filepath.Ext(entry.Name()))
		if extension == "" {
			extension = "[no extension]"
		}
		fileMetrics := scanFile(path, styles[extension], &walkErrors)
		if fileMetrics == nil {
			return nil
		}
		group := byExtension[extension]
		if group == nil {
			group = &metrics{}
			byExtension[extension] = group
		}
		*group = add(*group, *fileMetrics)
		total = add(total, *fileMetrics)
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "code-metrics: walk failed: %v\n", err)
		os.Exit(1)
	}

	extensions := make([]string, 0, len(byExtension))
	for extension := range byExtension {
		extensions = append(extensions, extension)
	}
	sort.Strings(extensions)
	fmt.Printf("%-18s %7s %9s %9s %9s %9s\n", "Extension", "Files", "Lines", "Code", "Comments", "Blank")
	for _, extension := range extensions {
		m := byExtension[extension]
		fmt.Printf("%-18s %7d %9d %9d %9d %9d\n", extension, m.files, m.lines, m.code, m.comment, m.blank)
	}
	fmt.Printf("%-18s %7d %9d %9d %9d %9d\n", "TOTAL", total.files, total.lines, total.code, total.comment, total.blank)
	for _, message := range walkErrors {
		fmt.Fprintf(os.Stderr, "code-metrics: warning: %s\n", message)
	}
}

func add(a, b metrics) metrics {
	return metrics{a.files + b.files, a.lines + b.lines, a.blank + b.blank, a.code + b.code, a.comment + b.comment}
}

func scanFile(path string, style commentStyle, warnings *[]string) *metrics {
	file, err := os.Open(path)
	if err != nil {
		*warnings = append(*warnings, fmt.Sprintf("%s: %v", path, err))
		return nil
	}
	defer file.Close()

	result := &metrics{files: 1}
	reader := bufio.NewReader(file)
	inBlock := false
	for {
		line, readErr := reader.ReadString('\n')
		if len(line) > 0 {
			result.lines++
			trimmed := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"))
			if trimmed == "" {
				result.blank++
			} else if classify(trimmed, style, &inBlock) {
				result.comment++
			} else {
				result.code++
			}
		}
		if readErr != nil {
			if !errors.Is(readErr, io.EOF) {
				*warnings = append(*warnings, fmt.Sprintf("%s: %v", path, readErr))
				return nil
			}
			break
		}
	}
	return result
}

func classify(line string, style commentStyle, inBlock *bool) bool {
	if *inBlock {
		if end := strings.Index(line, "*/"); end >= 0 {
			*inBlock = false
			return strings.TrimSpace(line[end+2:]) == ""
		}
		return true
	}
	if style.line != "" && strings.HasPrefix(line, style.line) {
		return true
	}
	if style.block && strings.HasPrefix(line, "/*") {
		if end := strings.Index(line[2:], "*/"); end >= 0 {
			return strings.TrimSpace(line[end+4:]) == ""
		}
		*inBlock = true
		return true
	}
	return false
}
