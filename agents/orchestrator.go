package agents

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ANSHSINGH050404/devflow/memory"
	"github.com/ANSHSINGH050404/devflow/tools"

	"google.golang.org/genai"
)

// Orchestrator coordinates all agents in sequence
type Orchestrator struct {
	planner  *PlannerAgent
	coder    *CoderAgent
	tester   *TesterAgent
	reviewer *ReviewerAgent
	docs     *DocsAgent
}

// NewOrchestrator creates all agents with a shared Gemini client
func NewOrchestrator(client *genai.Client) *Orchestrator {
	return &Orchestrator{
		planner:  NewPlannerAgent(client),
		coder:    NewCoderAgent(client),
		tester:   NewTesterAgent(client),
		reviewer: NewReviewerAgent(client),
		docs:     NewDocsAgent(client),
	}
}

// Execute runs the full multi-agent pipeline for a task
func (o *Orchestrator) Execute(ctx context.Context, task string, outputDir string, interactive bool) error {
	ctx_mem := memory.NewSharedContext(task)

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output dir: %w", err)
	}

	startTotal := time.Now()

	// ─── PHASE 1: PLANNER ─────────────────────────────────────────────────────
	printPhase("1", "PLANNER", "Breaking down your task...")
	start := time.Now()

	plan, err := o.planner.Run(ctx, task)
	if err != nil {
		return fmt.Errorf("planner failed: %w", err)
	}
	ctx_mem.Add("Planner", plan)
	printOutput(plan)
	printDone(start)

	// Save plan
	if err := tools.WriteFile(filepath.Join(outputDir, "PLAN.md"), "# Implementation Plan\n\n"+plan); err != nil {
		printWarning("Could not save plan: " + err.Error())
	}

	if interactive {
		for {
			feedback := askUser("\nDoes this plan look good? (Press Enter to approve, or type feedback to revise): ")
			if feedback == "" {
				break
			}
			printPhase("1.1", "RE-PLAN", "Revising plan based on feedback...")
			taskWithFeedback := fmt.Sprintf("Original task: %s\n\nFeedback on previous plan: %s\n\nPlease provide an updated plan.", task, feedback)
			plan, err = o.planner.Run(ctx, taskWithFeedback)
			if err != nil {
				return fmt.Errorf("re-planner failed: %w", err)
			}
			ctx_mem.Add("Planner", plan)
			printOutput(plan)

			if err := tools.WriteFile(filepath.Join(outputDir, "PLAN.md"), "# Implementation Plan\n\n"+plan); err != nil {
				printWarning("Could not save plan: " + err.Error())
			}
		}
	}

	// ─── RETRY LOOP: CODER -> TESTER -> REVIEWER ──────────────────────────────
	var code, review string
	maxRetries := 3

	for attempt := 1; attempt <= maxRetries; attempt++ {
		// ─── PHASE 2: CODER ───────────────────────────────────────────────────────
		if attempt == 1 {
			printPhase("2", "CODER", "Writing implementation code...")
			start = time.Now()
			code, err = o.coder.Run(ctx, plan)
		} else {
			printPhase("2", "FIXER", fmt.Sprintf("Revising code (Attempt %d/%d)...", attempt, maxRetries))
			start = time.Now()
			code, err = o.coder.Revise(ctx, plan, code, review)
		}

		if err != nil {
			return fmt.Errorf("coder failed: %w", err)
		}
		ctx_mem.Add("Coder", code)
		printOutput(code)
		printDone(start)

		// Extract and save code blocks
		codeBlocks := tools.ExtractCodeBlocks(code)
		codeDir := filepath.Join(outputDir, "src")
		if len(codeBlocks) > 0 {
			saved, err := tools.SaveCodeBlocks(codeDir, codeBlocks)
			if err != nil {
				printWarning("Could not save some code files: " + err.Error())
			} else {
				fmt.Printf("  📁 Saved %d code file(s) to %s/\n", len(saved), codeDir)
			}
		}

		// ─── PHASE 2.5: TESTER ────────────────────────────────────────────────────
		printPhase("2.5", "TESTER", "Running tests/builds...")
		testCmd, err := o.tester.GetCommand(ctx, code)

		needsFix := false
		if err == nil && testCmd != "" && testCmd != "None" {
			fmt.Printf("  🏃 Running command: %s\n", testCmd)
			start = time.Now()
			res, err := tools.RunCommand(testCmd, codeDir)
			if err != nil {
				printWarning("Command execution failed to start: " + err.Error())
			} else {
				fmt.Println(res.FormatResult())
				printDone(start)
				if res.ExitCode != 0 {
					review = fmt.Sprintf("The tests/build failed with exit code %d:\n%s\n%s", res.ExitCode, res.Stdout, res.Stderr)
					needsFix = true
					if interactive {
						feedback := askUser("\nExecution failed. Should we ask the Coder to fix it? (y/n): ")
						if feedback != "y" && feedback != "" {
							needsFix = false
						}
					}
				}
			}
		}

		if needsFix {
			if attempt < maxRetries {
				continue // Jump back to FIXER
			} else {
				printWarning("Max retries reached. Proceeding with failing code.")
			}
		}

		// ─── PHASE 3: REVIEWER ────────────────────────────────────────────────────
		printPhase("3", "REVIEWER", "Reviewing code quality...")
		start = time.Now()

		review, err = o.reviewer.Run(ctx, code)
		if err != nil {
			return fmt.Errorf("reviewer failed: %w", err)
		}
		ctx_mem.Add("Reviewer", review)
		printOutput(review)
		printDone(start)

		// Check if reviewer found major issues
		lowerReview := strings.ToLower(review)
		if strings.Contains(lowerReview, "needs work") || strings.Contains(lowerReview, "major revision") {
			needsFix = true
			if interactive {
				feedback := askUser("\nReviewer requested changes. Should the Coder fix it? (y/n): ")
				if feedback != "y" && feedback != "" {
					needsFix = false
				}
			}
		}

		if needsFix && attempt < maxRetries {
			continue
		}

		break // Break the loop if everything succeeded or user opted to skip fixing
	}

	// Save review
	if err := tools.WriteFile(filepath.Join(outputDir, "REVIEW.md"), "# Code Review\n\n"+review); err != nil {
		printWarning("Could not save review: " + err.Error())
	}

	// ─── PHASE 4: DOCS ────────────────────────────────────────────────────────
	printPhase("4", "DOCS", "Writing documentation...")
	start = time.Now()

	docsInput := fmt.Sprintf("CODE:\n%s\n\nREVIEW:\n%s", code, review)
	docs, err := o.docs.Run(ctx, docsInput)
	if err != nil {
		return fmt.Errorf("docs agent failed: %w", err)
	}
	ctx_mem.Add("Docs", docs)
	printOutput(docs)
	printDone(start)

	// Save README
	if err := tools.WriteFile(filepath.Join(outputDir, "README.md"), docs); err != nil {
		printWarning("Could not save README: " + err.Error())
	}

	// ─── SUMMARY ──────────────────────────────────────────────────────────────
	printSummary(outputDir, time.Since(startTotal))
	return nil
}

// ── Printer helpers ───────────────────────────────────────────────────────────

func printPhase(num, name, desc string) {
	fmt.Printf("\n\033[1;36m┌─────────────────────────────────────────┐\033[0m\n")
	fmt.Printf("\033[1;36m│  Phase %s: %-5s  \033[0;37m%-22s\033[1;36m│\033[0m\n", num, name, desc)
	fmt.Printf("\033[1;36m└─────────────────────────────────────────┘\033[0m\n\n")
}

func printOutput(content string) {
	// Print with a subtle indent
	fmt.Printf("\033[0;37m%s\033[0m\n", content)
}

func printDone(start time.Time) {
	fmt.Printf("\n\033[1;32m  ✓ Done in %.2fs\033[0m\n", time.Since(start).Seconds())
}

func printWarning(msg string) {
	fmt.Printf("\033[1;33m  ⚠ %s\033[0m\n", msg)
}

func printSummary(outputDir string, total time.Duration) {
	fmt.Printf("\n\033[1;32m╔══════════════════════════════════════════╗\033[0m\n")
	fmt.Printf("\033[1;32m║  ✅  DevFlow Complete!                    ║\033[0m\n")
	fmt.Printf("\033[1;32m╚══════════════════════════════════════════╝\033[0m\n")
	fmt.Printf("\n  📂 Output saved to: \033[1;34m%s/\033[0m\n", outputDir)
	fmt.Printf("     ├── PLAN.md       (implementation plan)\n")
	fmt.Printf("     ├── src/          (generated code files)\n")
	fmt.Printf("     ├── REVIEW.md     (code review)\n")
	fmt.Printf("     └── README.md     (documentation)\n")
	fmt.Printf("\n  ⏱  Total time: \033[1;33m%.2fs\033[0m\n\n", total.Seconds())
}

func askUser(prompt string) string {
	fmt.Printf("\033[1;33m%s\033[0m", prompt)
	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)
}
