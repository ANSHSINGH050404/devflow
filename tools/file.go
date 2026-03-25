package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FileWriter writes content to a file, creating dirs as needed
func WriteFile(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %w", dir, err)
	}
	return os.WriteFile(path, []byte(content), 0644)
}

// ReadFile reads content from a file
func ReadFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", path, err)
	}
	return string(data), nil
}

// ExtractCodeBlocks pulls code from markdown-style ```lang ... ``` fences
func ExtractCodeBlocks(content string) map[string]string {
	blocks := make(map[string]string)
	lines := strings.Split(content, "\n")
	var inBlock bool
	var lang string
	var current strings.Builder
	blockCount := make(map[string]int)

	for _, line := range lines {
		if strings.HasPrefix(line, "```") && !inBlock {
			inBlock = true
			lang = strings.TrimPrefix(line, "```")
			lang = strings.TrimSpace(lang)
			if lang == "" {
				lang = "text"
			}
			current.Reset()
			continue
		}
		if line == "```" && inBlock {
			inBlock = false
			blockCount[lang]++
			key := lang
			if blockCount[lang] > 1 {
				key = fmt.Sprintf("%s_%d", lang, blockCount[lang])
			}
			blocks[key] = current.String()
			continue
		}
		if inBlock {
			current.WriteString(line + "\n")
		}
	}
	return blocks
}

// SaveCodeBlocks saves extracted code blocks to an output directory
func SaveCodeBlocks(outputDir string, blocks map[string]string) ([]string, error) {
	var saved []string
	extMap := map[string]string{
		"go":         ".go",
		"python":     ".py",
		"javascript": ".js",
		"typescript": ".ts",
		"bash":       ".sh",
		"sh":         ".sh",
		"yaml":       ".yaml",
		"json":       ".json",
		"text":       ".txt",
	}

	for lang, code := range blocks {
		baseLang := strings.Split(lang, "_")[0]
		ext, ok := extMap[baseLang]
		if !ok {
			ext = ".txt"
		}
		filename := filepath.Join(outputDir, fmt.Sprintf("%s%s", lang, ext))
		if err := WriteFile(filename, code); err != nil {
			return saved, err
		}
		saved = append(saved, filename)
	}
	return saved, nil
}
