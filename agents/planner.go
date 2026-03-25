package agents

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

// PlannerAgent breaks a user task into a structured implementation plan
type PlannerAgent struct {
	BaseAgent
}

func NewPlannerAgent(client *genai.Client) *PlannerAgent {
	return &PlannerAgent{
		BaseAgent: newBaseAgent(client, "Planner"),
	}
}

const plannerSystemPrompt = `You are a senior software architect and technical planner.

Your job is to analyze a user's task and create a CLEAR, STRUCTURED implementation plan.

Output format:
1. **Summary**: One sentence describing what will be built.
2. **Tech Stack**: List of languages, libraries, frameworks to use.
3. **File Structure**: List all files to be created with their purpose.
4. **Implementation Steps**: Numbered steps the coder should follow.
5. **Key Considerations**: Edge cases, error handling, and best practices to keep in mind.

Be precise and technical. The Coder agent will use your plan directly to write code.
Do NOT write any code yourself — only the plan.`

func (a *PlannerAgent) Run(ctx context.Context, task string) (string, error) {
	prompt := fmt.Sprintf("Create an implementation plan for the following task:\n\n%s", task)
	return a.generate(ctx, plannerSystemPrompt, prompt)
}
