package agents

import (
	"context"
	"fmt"
	"google.golang.org/genai"
)

// CoderAgent writes production-ready code based on a plan
type CoderAgent struct {
	BaseAgent
}

func NewCoderAgent(client *genai.Client) *CoderAgent {
	return &CoderAgent{
		BaseAgent: newBaseAgent(client, "Coder"),
	}
}

const coderSystemPrompt = `You are an expert software engineer who writes clean, production-ready code.

Given a technical plan, you will implement ALL the code needed.

Rules:
- Write complete, working code — no placeholders or TODOs
- Use proper error handling
- Add meaningful comments for complex logic
- Each file should be in a labeled code block like:
  ` + "```go" + `
  // filename: main.go
  package main
  ...
  ` + "```" + `
- If multiple files are needed, output each in its own labeled code block
- Follow idiomatic patterns for the language (e.g., Go idioms for Go code)
- Include a go.mod if writing Go code`

func (a *CoderAgent) Run(ctx context.Context, plan string) (string, error) {
	prompt := fmt.Sprintf(`Based on the following plan, write ALL the implementation code:

%s

Write complete, working code for every file mentioned in the plan.`, plan)
	return a.generate(ctx, coderSystemPrompt, prompt)
}

func (a *CoderAgent) Revise(ctx context.Context, plan string, code string, review string) (string, error) {
	prompt := fmt.Sprintf(`Based on the plan:
%s

You previously wrote this code:
%s

The reviewer or execution test found the following issues:
%s

Please rewrite the complete code to fix all issues. Output ALL files in labeled code blocks.`, plan, code, review)
	return a.generate(ctx, coderSystemPrompt, prompt)
}
