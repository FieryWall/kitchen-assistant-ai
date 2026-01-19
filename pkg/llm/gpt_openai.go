package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"kitchenassistant/pkg/registry"
	"kitchenassistant/pkg/utils"
	"net/http"
	"os"
	"sync"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type GPT4o_RemoteLLMProvider struct {
	client       openai.Client
	systemPrompt string
}

const OpenAiApiKey = "OPENAI_API_KEY"

func NewRemoteLLMProvider_GPT4o(systemPrompt string) (*GPT4o_RemoteLLMProvider, error) {
	apiKey := os.Getenv(OpenAiApiKey)
	if apiKey == "" {
		return nil, fmt.Errorf("%s environment variable not set", OpenAiApiKey)
	}

	if systemPrompt == "" {
		return nil, fmt.Errorf("SYSTEM_PROMPT is empty")
	}

	opts := []option.RequestOption{option.WithAPIKey(apiKey)}
	if utils.VerboseLogging {
		opts = append(
			opts,
			option.WithHTTPClient(&http.Client{Transport: &utils.LoggingRoundTripper{Next: http.DefaultTransport}}),
		)
	}
	openAiClient := openai.NewClient(opts...)

	return &GPT4o_RemoteLLMProvider{
		client:       openAiClient,
		systemPrompt: systemPrompt,
	}, nil
}

type openAIMessagesContainer struct {
	messages *[]openai.ChatCompletionMessageParamUnion
}

func (o *openAIMessagesContainer) isDialogue() bool { return true }

func (rlp *GPT4o_RemoteLLMProvider) CreateFirstMessage(userPrompt string) Dialogue {
	dialogue := &openAIMessagesContainer{
		messages: &[]openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(rlp.systemPrompt),
			openai.UserMessage(userPrompt),
		},
	}
	return dialogue
}

func (rlp *GPT4o_RemoteLLMProvider) AddUserMessage(inputMessages Dialogue, userPrompt string) Dialogue {
	messages := *inputMessages.(*openAIMessagesContainer).messages
	messages = append(messages, openai.UserMessage(userPrompt))
	return &openAIMessagesContainer{messages: &messages}
}

func (rlp *GPT4o_RemoteLLMProvider) GenerateResponse(inputMessages Dialogue) (Dialogue, string, error) {
	messages := *inputMessages.(*openAIMessagesContainer).messages

	ctx := context.Background()
	params := openai.ChatCompletionNewParams{
		Seed:     openai.Int(0),
		Model:    openai.ChatModelGPT4o,
		Messages: messages,
	}

	completion, err := rlp.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get completion from OpenAI: %v", err)
	}

	message := completion.Choices[0].Message
	messages = append(messages, message.ToParam())
	return &openAIMessagesContainer{messages: &messages}, message.Content, nil
}

func (rlp *GPT4o_RemoteLLMProvider) GenerateResponseWithTools(inputMessages Dialogue, toolRegistry *registry.ToolRegistry) (Dialogue, string, error) {
	messages := *inputMessages.(*openAIMessagesContainer).messages

	ctx := context.Background()

	params := openai.ChatCompletionNewParams{
		Messages: messages,
		Seed:     openai.Int(0),
		Model:    openai.ChatModelGPT4o,
	}

	if toolRegistry != nil {
		functionsDefinitions, err := buildFunctionDefinition(toolRegistry.GetDefinitions())
		if err != nil {
			return nil, "", fmt.Errorf("failed to build function definition: %v", err)
		}
		params.Tools = []openai.ChatCompletionToolUnionParam{}
		for _, functionDefinition := range *functionsDefinitions {
			params.Tools = append(params.Tools, openai.ChatCompletionFunctionTool(functionDefinition))
		}
	}

	var message openai.ChatCompletionMessage
	for {
		completion, err := rlp.client.Chat.Completions.New(ctx, params)
		if err != nil {
			return nil, "", fmt.Errorf("failed to get completion from OpenAI: %v", err)
		}

		message = completion.Choices[0].Message
		params.Messages = append(params.Messages, message.ToParam())

		toolCalls := message.ToolCalls
		if len(toolCalls) == 0 {
			break
		}

		var wg sync.WaitGroup
		completedChans := make(chan registry.ToolCallResult, len(toolCalls))
		for _, toolCall := range toolCalls {
			argsJson := []byte(toolCall.Function.Arguments)

			toolChan, err := toolRegistry.CallTool(toolCall.Function.Name, &argsJson)
			if err != nil {
				println(err.Error())
				continue
			}

			wg.Add(1)

			go func(rc <-chan registry.ToolCallResult, toolCallId string) {
				defer wg.Done()
				result := <-rc
				result.ToolCallId = toolCallId
				completedChans <- result
			}(toolChan, toolCall.ID)
		}
		wg.Wait()
		close(completedChans)

		for result := range completedChans {
			if result.Error != nil {
				println(result.Error.Error())
				params.Messages = append(params.Messages, openai.ToolMessage(fmt.Sprintf("Error: %v", result.Error), result.ToolCallId))
			} else {
				params.Messages = append(params.Messages, openai.ToolMessage(result.Result, result.ToolCallId))
			}
		}
	}

	resultMessages := make([]openai.ChatCompletionMessageParamUnion, len(params.Messages))
	copy(resultMessages, params.Messages)
	return &openAIMessagesContainer{messages: &resultMessages}, message.Content, nil
}

func buildFunctionDefinition(toolsJsonSchemas *[][]byte) (*[]openai.FunctionDefinitionParam, error) {
	if toolsJsonSchemas == nil || len(*toolsJsonSchemas) == 0 {
		return nil, fmt.Errorf("toolsJsonSchemas is empty")
	}

	functionDefinitions := make([]openai.FunctionDefinitionParam, len(*toolsJsonSchemas))
	for i, toolJsonSchema := range *toolsJsonSchemas {
		schema := &universalToolSchema{}
		err := json.Unmarshal(toolJsonSchema, schema)
		if err != nil {
			return nil, err
		}

		var cleanProperty func(prop any) any
		var cleanProperties func(props map[string]any) map[string]any

		cleanProperty = func(prop any) any {
			if prop == nil {
				return map[string]any{}
			}

			if propMap, ok := prop.(map[string]any); ok {
				if _, exists := propMap["properties"]; exists {
					propMap["properties"] = cleanProperties(propMap["properties"].(map[string]any))
				}
				if _, exists := propMap["items"]; exists {
					propMap["items"] = cleanProperty(propMap["items"])
				}
				propMap["additionalProperties"] = false
				return propMap
			}

			return prop
		}

		cleanProperties = func(props map[string]any) map[string]any {
			if props == nil {
				return make(map[string]any)
			}
			cleanedResult := make(map[string]any)
			for key, value := range props {
				cleanedResult[key] = cleanProperty(value)
			}
			return cleanedResult
		}

		functionDefinitions[i] = openai.FunctionDefinitionParam{
			Name:        schema.Name,
			Description: openai.String(schema.Description),
			Strict:      openai.Bool(true),
			Parameters: openai.FunctionParameters{
				"type":                 schema.InputSchema.Type,
				"properties":           cleanProperties(schema.InputSchema.Properties),
				"required":             schema.InputSchema.Required,
				"additionalProperties": false,
			},
		}
	}
	return &functionDefinitions, nil
}
