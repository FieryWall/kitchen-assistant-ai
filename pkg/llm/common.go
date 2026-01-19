package llm

import (
	"kitchenassistant/pkg/registry"
)

type LLMProvider interface {
	CreateFirstMessage(userPrompt string) Dialogue
	AddUserMessage(dialogue Dialogue, userPrompt string) Dialogue
	GenerateResponse(dialogue Dialogue) (Dialogue, string, error)
	GenerateResponseWithTools(dialogue Dialogue, toolRegistry *registry.ToolRegistry) (Dialogue, string, error)
}

type Dialogue interface {
	isDialogue() bool
}

type universalToolInputSchema struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties"`
	Required   []string       `json:"required"`
}

type indicator struct {
	Name string `json:"name"`
}

type universalToolSchema struct {
	indicator
	Name        string                   `json:"name"`
	Description string                   `json:"description"`
	InputSchema universalToolInputSchema `json:"input_schema"`
}

type LLM string

const (
	OpenAI    LLM = "openai"
	Anthropic LLM = "anthropic"
)
