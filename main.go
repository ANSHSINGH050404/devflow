package main

import (
	"context"
	"fmt"
	"github.com/ANSHSINGH050404/devflow/agents"
	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	outputDir   string
	model       string
	interactive bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "devflow \"<task>\"",
		Short: "🤖 Multi-agent dev workflow powered by Gemini",
		Long: `
  ██████╗ ███████╗██╗   ██╗███████╗██╗      ██████╗ ██╗    ██╗
  ██╔══██╗██╔════╝██║   ██║██╔════╝██║     ██╔═══██╗██║    ██║
  ██║  ██║█████╗  ██║   ██║█████╗  ██║     ██║   ██║██║ █╗ ██║
  ██║  ██║██╔══╝  ╚██╗ ██╔╝██╔══╝  ██║     ██║   ██║██║███╗██║
  ██████╔╝███████╗ ╚████╔╝ ██║     ███████╗╚██████╔╝╚███╔███╔╝
  ╚═════╝ ╚══════╝  ╚═══╝  ╚═╝     ╚══════╝ ╚═════╝  ╚══╝╚══╝

  Multi-Agent Dev Workflow · Powered by Go + Gemini

  4 AI agents collaborate on your task:
    🧠 Planner  → Breaks task into a structured plan
    💻 Coder    → Writes production-ready code
    🔍 Reviewer → Reviews for bugs and security issues
    📝 Docs     → Generates README documentation
`,
		Example: `  devflow "build a REST API for a todo app in Go"
  devflow "create a CLI weather tool using Python" --output ./weather-tool
  devflow "write a Redis cache wrapper in Go"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(args[0])
		},
	}

	rootCmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory (default: ./devflow-output-<timestamp>)")
	rootCmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "Enable human-in-the-loop interactive mode")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func run(task string) error {
	// Try loading .env file, but ignore error if it doesn't exist
	_ = godotenv.Load()

	// Validate API key
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return fmt.Errorf(`GEMINI_API_KEY not set.

  Get your free API key at: https://aistudio.google.com
  Then run: export GEMINI_API_KEY=your_key_here`)
	}

	// Set output directory
	if outputDir == "" {
		timestamp := time.Now().Format("20060102-150405")
		slug := slugify(task)
		outputDir = filepath.Join(".", fmt.Sprintf("devflow-%s-%s", slug, timestamp))
	}

	// Print banner
	printBanner(task, outputDir)

	// Create Gemini client
	ctx := context.Background()
	client, err := agents.NewGeminiClient(ctx, apiKey)
	if err != nil {
		return fmt.Errorf("failed to initialize Gemini: %w", err)
	}

	// Create orchestrator and run
	orch := agents.NewOrchestrator(client)
	return orch.Execute(ctx, task, outputDir, interactive)
}

func printBanner(task, outDir string) {
	fmt.Printf("\n\033[1;35m🚀 DevFlow\033[0m · Multi-Agent Workflow\n")
	fmt.Printf("\033[0;37m─────────────────────────────────────────────\033[0m\n")
	fmt.Printf("  Task:   \033[1;37m%s\033[0m\n", task)
	fmt.Printf("  Output: \033[1;34m%s\033[0m\n", outDir)
	fmt.Printf("  Model:  \033[1;32mgemini-2.0-flash\033[0m\n")
	fmt.Printf("\033[0;37m─────────────────────────────────────────────\033[0m\n")
}

// slugify creates a short filename-safe slug from the task
func slugify(task string) string {
	words := strings.Fields(strings.ToLower(task))
	if len(words) > 4 {
		words = words[:4]
	}
	var parts []string
	for _, w := range words {
		clean := strings.Map(func(r rune) rune {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				return r
			}
			return -1
		}, w)
		if clean != "" {
			parts = append(parts, clean)
		}
	}
	return strings.Join(parts, "-")
}
