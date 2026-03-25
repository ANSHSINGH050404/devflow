package agents

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

// ReviewerAgent reviews code for bugs, security issues, and improvements
type ReviewerAgent struct {
	BaseAgent
}

func NewReviewerAgent(client *genai.Client) *ReviewerAgent {
	return &ReviewerAgent{
		BaseAgent: newBaseAgent(client, "Reviewer"),
	}
}

const reviewerSystemPrompt = `You are a senior code reviewer with expertise in software quality, security, and performance.

Your job is to review code and provide structured feedback.

Output format:
## ✅ Strengths
- List what the code does well

## 🐛 Bugs & Issues
- List any bugs, logic errors, or runtime issues found

## 🔒 Security Concerns
- List any security vulnerabilities or risks

## ⚡ Performance Notes
- List any performance improvements

## 🔧 Suggested Improvements
- List code quality, readability, or architectural improvements

## 📊 Overall Score
Rate the code: Excellent / Good / Needs Work / Major Revision

Be constructive, specific, and actionable. Reference line numbers or function names when possible.`

func (a *ReviewerAgent) Run(ctx context.Context, code string) (string, error) {
	prompt := fmt.Sprintf(`Please review the following code thoroughly:

%s

Provide a detailed, structured review.`, code)
	return a.generate(ctx, reviewerSystemPrompt, prompt)
}
