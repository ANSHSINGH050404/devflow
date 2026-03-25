package agents

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

// Agent is the common interface all agents implement
type Agent interface {
	Name() string
	Run(ctx context.Context, input string) (string, error)
}

// BaseAgent holds the shared Gemini client and model config
type BaseAgent struct {
	client    *genai.Client
	model     string
	agentName string
}

func newBaseAgent(client *genai.Client, name string) BaseAgent {
	return BaseAgent{
		client:    client,
		model:     "gemini-2.0-flash",
		agentName: name,
	}
}

func (b *BaseAgent) Name() string {
	return b.agentName
}

// generate calls Gemini with a system prompt + user message
func (b *BaseAgent) generate(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				{Text: systemPrompt},
			},
		},
		Temperature: genai.Ptr[float32](0.7),
	}

	result, err := b.client.Models.GenerateContent(
		ctx,
		b.model,
		genai.Text(userMessage),
		config,
	)
	if err != nil {
		return "", fmt.Errorf("[%s] generation failed: %w", b.agentName, err)
	}

	return result.Text(), nil
}

// NewGeminiClient creates a shared Gemini client
func NewGeminiClient(ctx context.Context, apiKey string) (*genai.Client, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}
	return client, nil
}
