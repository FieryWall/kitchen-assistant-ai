package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"kitchenassistant/pkg/registry"
	"os"
	"sync"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/shared/constant"
)

const AnthropicApiKey = "ANTHROPIC_API_KEY"

type AnthropicRemoteLLMProvider struct {
	client       *anthropic.Client
	systemPrompt string
}

func NewRemoteLLMProvider_ClaudeSonnet4(systemPrompt string) (*AnthropicRemoteLLMProvider, error) {
	apiKey := os.Getenv(AnthropicApiKey)
	if apiKey == "" {
		return nil, fmt.Errorf("%s environment variable not set", AnthropicApiKey)
	}

	if systemPrompt == "" {
		return nil, fmt.Errorf("SYSTEM_PROMPT is empty")
	}

	anthropicClient := anthropic.NewClient(option.WithAPIKey(apiKey))

	return &AnthropicRemoteLLMProvider{
		client:       &anthropicClient,
		systemPrompt: systemPrompt,
	}, nil
}

type anthropicMessagesContainer struct {
	messages *[]anthropic.MessageParam
}

func (o *anthropicMessagesContainer) isDialogue() bool { return true }

func (rlp *AnthropicRemoteLLMProvider) CreateFirstMessage(userPrompt string) Dialogue {
	dialogue := &anthropicMessagesContainer{
		messages: &[]anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt)),
		},
	}
	return dialogue
}

func (rlp *AnthropicRemoteLLMProvider) AddUserMessage(inputMessages Dialogue, userPrompt string) Dialogue {
	messages := *inputMessages.(*anthropicMessagesContainer).messages
	messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock(userPrompt)))
	return &anthropicMessagesContainer{messages: &messages}
}

func (rlp *AnthropicRemoteLLMProvider) GenerateResponse(inputMessages Dialogue) (Dialogue, string, error) {
	messages := *inputMessages.(*anthropicMessagesContainer).messages

	ctx := context.Background()

	params := anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_0,
		MaxTokens: 1024,
		System: []anthropic.TextBlockParam{
			{Text: rlp.systemPrompt},
		},
		Messages: messages,
	}

	message, err := rlp.client.Messages.New(ctx, params)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get completion from Anthropic: %w", err)
	}

	messages = append(messages, message.ToParam())
	return &anthropicMessagesContainer{messages: &messages}, message.Content[0].Text, nil
}

func (rlp *AnthropicRemoteLLMProvider) GenerateResponseWithTools(
	inputMessages Dialogue,
	toolRegistry *registry.ToolRegistry,
) (Dialogue, string, error) {
	messages := *inputMessages.(*anthropicMessagesContainer).messages

	ctx := context.Background()

	params := anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet4_0,
		MaxTokens: 1024,
		System: []anthropic.TextBlockParam{
			{Text: rlp.systemPrompt},
		},
		Messages: messages,
	}

	if toolRegistry != nil {
		anthropicTools, err := buildAnthropicToolDefinition(toolRegistry.GetDefinitions())
		if err != nil {
			return nil, "", fmt.Errorf("failed to build anthropic tool definition: %v", err)
		}

		params.Tools = make([]anthropic.ToolUnionParam, len(*anthropicTools))
		for i, toolParam := range *anthropicTools {
			params.Tools[i] = anthropic.ToolUnionParam{OfTool: &toolParam}
		}
	}

	var outputText string
	for {
		message, err := rlp.client.Messages.New(ctx, params)
		if err != nil {
			return nil, "", fmt.Errorf("failed to get completion from Anthropic: %w", err)
		}

		withTools := false
		textBlocks := ""
		for _, block := range message.Content {
			switch block := block.AsAny().(type) {
			case anthropic.TextBlock:
				textBlocks += block.Text + "\n"
			case anthropic.ToolUseBlock:
				withTools = true
			}
		}

		params.Messages = append(params.Messages, message.ToParam())
		if !withTools {
			break
		}

		outputText += textBlocks
		toolResults := []anthropic.ContentBlockParamUnion{}

		var wg sync.WaitGroup
		completedChans := make(chan registry.ToolCallResult, len(message.Content))
		for _, block := range message.Content {
			switch variant := block.AsAny().(type) {
			case anthropic.ToolUseBlock:
				wg.Add(1)
				jsonInput := []byte(variant.JSON.Input.Raw())
				responseChan, err := toolRegistry.CallTool(variant.Name, &jsonInput)
				if err != nil {
					println(err.Error())
					continue
				}

				go func(ch <-chan registry.ToolCallResult, v anthropic.ToolUseBlock) {
					defer wg.Done()
					result := <-ch
					result.ToolCallId = v.ID
					completedChans <- result
				}(responseChan, variant)
			}
		}
		wg.Wait()
		close(completedChans)

		for result := range completedChans {
			if result.Error != nil {
				toolResults = append(toolResults, anthropic.NewToolResultBlock(result.ToolCallId, result.Error.Error(), true))
			} else {
				toolResults = append(toolResults, anthropic.NewToolResultBlock(result.ToolCallId, result.Result, false))
			}
		}

		params.Messages = append(params.Messages, anthropic.NewUserMessage(toolResults...))
	}

	resultMessages := make([]anthropic.MessageParam, len(params.Messages))
	copy(resultMessages, params.Messages)
	return &anthropicMessagesContainer{messages: &resultMessages}, outputText, nil
}

func buildAnthropicToolDefinition(toolsJsonSchemas *[][]byte) (*[]anthropic.ToolParam, error) {
	if toolsJsonSchemas == nil || len(*toolsJsonSchemas) == 0 {
		return nil, fmt.Errorf("toolsJsonSchemas is empty")
	}

	toolParams := make([]anthropic.ToolParam, len(*toolsJsonSchemas))
	for i, toolJsonSchema := range *toolsJsonSchemas {
		schema := &universalToolSchema{}
		err := json.Unmarshal(toolJsonSchema, schema)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal tool schema: %w", err)
		}

		toolParams[i] = anthropic.ToolParam{
			Name:        schema.Name,
			Description: anthropic.String(schema.Description),
			InputSchema: anthropic.ToolInputSchemaParam{
				Properties: schema.InputSchema.Properties,
				Required:   schema.InputSchema.Required,
				Type:       constant.Object(schema.InputSchema.Type),
			},
		}
	}
	return &toolParams, nil
}
