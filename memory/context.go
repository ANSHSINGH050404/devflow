package memory

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// AgentMessage represents a single agent's output
type AgentMessage struct {
	Agent     string
	Content   string
	Timestamp time.Time
}

// SharedContext holds all conversation/agent state
type SharedContext struct {
	mu       sync.RWMutex
	messages []AgentMessage
	task     string
}

func NewSharedContext(task string) *SharedContext {
	return &SharedContext{
		task:     task,
		messages: []AgentMessage{},
	}
}

// Add stores an agent's output
func (c *SharedContext) Add(agent, content string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messages = append(c.messages, AgentMessage{
		Agent:     agent,
		Content:   content,
		Timestamp: time.Now(),
	})
}

// GetTask returns the original task
func (c *SharedContext) GetTask() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.task
}

// GetAll returns the full conversation history as a formatted string
func (c *SharedContext) GetAll() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Original Task: %s\n\n", c.task))
	for _, m := range c.messages {
		sb.WriteString(fmt.Sprintf("=== %s ===\n%s\n\n", m.Agent, m.Content))
	}
	return sb.String()
}

// GetLast returns the most recent agent output
func (c *SharedContext) GetLast() string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(c.messages) == 0 {
		return ""
	}
	return c.messages[len(c.messages)-1].Content
}

// GetByAgent returns the output of a specific agent
func (c *SharedContext) GetByAgent(agentName string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for i := len(c.messages) - 1; i >= 0; i-- {
		if c.messages[i].Agent == agentName {
			return c.messages[i].Content
		}
	}
	return ""
}
