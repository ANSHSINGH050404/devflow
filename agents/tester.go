package agents

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

// TesterAgent extracts the shell command needed to test or build code
type TesterAgent struct {
	BaseAgent
}

func NewTesterAgent(client *genai.Client) *TesterAgent {
	return &TesterAgent{
		BaseAgent: newBaseAgent(client, "Tester"),
	}
}

const testerSystemPrompt = `You are a CI/CD test command extractor.
Given the code, output ONLY the single shell command to build or test it.
Do not wrap it in markdown or add any other text. Just the raw command.
Example: go build ./...
Example: python -m unittest discover
Example: npm install && npm test`

func (a *TesterAgent) GetCommand(ctx context.Context, code string) (string, error) {
	prompt := fmt.Sprintf("What is the single shell command to build or test this code?\n\n%s", code)
	res, err := a.generate(ctx, testerSystemPrompt, prompt)
	if err != nil {
		return "", err
	}
	// Clean up any potential markdown wrapping
	res = strings.TrimSpace(res)
	res = strings.TrimPrefix(res, "`")
	res = strings.TrimSuffix(res, "`")
	res = strings.TrimPrefix(res, "bash")
	res = strings.TrimPrefix(res, "sh")
	res = strings.TrimSpace(res)
	return res, nil
}
