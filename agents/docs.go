package agents

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

// DocsAgent generates comprehensive documentation for the code
type DocsAgent struct {
	BaseAgent
}

func NewDocsAgent(client *genai.Client) *DocsAgent {
	return &DocsAgent{
		BaseAgent: newBaseAgent(client, "Docs"),
	}
}

const docsSystemPrompt = `You are a technical writer who creates clear, comprehensive documentation.

Given code and a review, generate a complete README.md for the project.

The README must include:
# Project Title
A one-line description.

## 🚀 Features
Bullet list of key features.

## 📦 Prerequisites
What needs to be installed.

## ⚙️ Installation
Step-by-step setup instructions with code blocks.

## 🔧 Usage
How to run and use the project, with examples.

## 📁 Project Structure
File tree with descriptions.

## 🔌 API Reference (if applicable)
Document any public functions, endpoints, or interfaces.

## 🧪 Testing
How to run tests.

## 📝 Notes
Any important caveats, known limitations, or future improvements.

Write in clean Markdown. Be thorough but concise.`

func (a *DocsAgent) Run(ctx context.Context, codeAndReview string) (string, error) {
	prompt := fmt.Sprintf(`Generate a comprehensive README.md for this project.

Here is the code and review:

%s`, codeAndReview)
	return a.generate(ctx, docsSystemPrompt, prompt)
}
