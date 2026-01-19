package agents

import (
	"fmt"
	"kitchenassistant/internal/tools"
	"kitchenassistant/pkg/llm"
	"kitchenassistant/pkg/registry"
	"kitchenassistant/pkg/utils"
)

type ThermometerAgent struct{}

func NewThermometerAgent() *ThermometerAgent { return &ThermometerAgent{} }

func (ta *ThermometerAgent) Run(llmProviderName llm.LLM) error {
	// create session
	session := tools.NewSteakCookingSession()

	// create tools
	recepieLookupTool, err := tools.NewRecipeLookupTool(session, llmProviderName)
	if err != nil {
		return fmt.Errorf("error creating RecipeLookupTool: %v", err)
	}

	cookingProfileSetTool := tools.NewCookingProfileSetTool(session)
	flipSteakTool := tools.NewFlipSteakTool(session)
	heatControlTool := tools.NewHeatControlTool(session)
	thermometerReadTool := tools.NewThermometerReadTool(session)
	timerSetTool := tools.NewTimerSetTool(session)

	// create toolsRegistry
	toolsRegistry := registry.NewToolRegistry()

	// register tools
	toolsRegistry.Register(cookingProfileSetTool)
	toolsRegistry.Register(flipSteakTool)
	toolsRegistry.Register(heatControlTool)
	toolsRegistry.Register(recepieLookupTool)
	toolsRegistry.Register(thermometerReadTool)
	toolsRegistry.Register(timerSetTool)

	// select LLM provider
	llmProvider, err := SelectProvider(llmProviderName)
	if err != nil {
		return err
	}

	print("User: ")
	userMessage, exit := utils.AwaitUserInput()
	if exit {
		return nil
	}
	dialogue := llmProvider.CreateFirstMessage(userMessage)

	// start interaction loop
	for {
		println()
		println("[Agent]")

		var agentMessage string
		dialogue, agentMessage, err = llmProvider.GenerateResponseWithTools(dialogue, toolsRegistry)
		if err != nil {
			return err
		}
		println("Agent: " + agentMessage)

		println()
		session.PassTime()
		print("User: ")
		userMessage, exit = utils.AwaitUserInput()
		if exit {
			return nil
		}
		dialogue = llmProvider.AddUserMessage(dialogue, userMessage)
	}
}

func SelectProvider(llmProviderName llm.LLM) (llm.LLMProvider, error) {
	var llmProvider llm.LLMProvider
	var err error
	switch llmProviderName {
	case llm.OpenAI:
		llmProvider, err = llm.NewRemoteLLMProvider_GPT4o(string(systemPrompt))
	case llm.Anthropic:
		llmProvider, err = llm.NewRemoteLLMProvider_ClaudeSonnet4(string(systemPrompt))
	}
	return llmProvider, err
}
