package tools

import (
	"encoding/json"
	"fmt"
	"kitchenassistant/pkg/llm"
)

type RecipeLookupTool struct {
	definition  []byte
	session     *SteakCookingSession
	llmProvider llm.LLMProvider
	validator   toolValidator[recipeLookupArgsDto]
}

func NewRecipeLookupTool(session *SteakCookingSession, llmProviderName llm.LLM) (*RecipeLookupTool, error) {
	llmProvider, err := SelectProvider(llmProviderName)
	if err != nil {
		return nil, fmt.Errorf("error selecting LLM provider for RecipeLookupTool: %v", err)
	}

	return &RecipeLookupTool{
		definition:  recipeLookupToolDefinition,
		llmProvider: llmProvider,
		session:     session,
		validator:   &recipeLookupToolValidator{},
	}, nil
}

func (rlt *RecipeLookupTool) GetName() string { return "recipe_lookup" }

func (rlt *RecipeLookupTool) GetDefinition() []byte { return rlt.definition }

type recipeLookupArgsDto struct {
	Dish     string   `json:"dish"`
	Doneness Doneness `json:"doneness"`
}

type recipeDto struct {
	TargetTemperature int    `json:"target_temp"`
	TargetRange       [2]int `json:"target_range"`
	HoldTime          int    `json:"hold_time"` // in seconds
}

func (rlt *RecipeLookupTool) Call(argsJson *[]byte) (string, error) {
	var args recipeLookupArgsDto
	if err := json.Unmarshal(*argsJson, &args); err != nil {
		return "", fmt.Errorf("error parsing RecipeLookupTool arguments: %v", err)
	}

	isValid, err := rlt.validator.validate(&args)
	if !isValid {
		return "", err
	}

	dialogue := rlt.llmProvider.CreateFirstMessage(
		fmt.Sprintf("Help me define parameters for %s steak with %s doneness.", args.Dish, args.Doneness))

	_, response, err := rlt.llmProvider.GenerateResponse(dialogue)
	if err != nil {
		return "", fmt.Errorf("error generating response from LLM: %v", err)
	}

	var recipe recipeDto
	if err := json.Unmarshal([]byte(response), &recipe); err != nil {
		return "", fmt.Errorf("error parsing RecipeLookupTool response: %v %s", err, string(response))
	}

	rlt.session.targetTemperature = recipe.TargetTemperature
	rlt.session.targetRangeMin = recipe.TargetRange[0]
	rlt.session.targetRangeMax = recipe.TargetRange[1]
	rlt.session.holdTime = recipe.HoldTime

	responseStr := fmt.Sprintf("{\"target_temp\": %d, \"target_range\": [%d, %d], \"hold_time\": %d}",
		recipe.TargetTemperature,
		recipe.TargetRange[0],
		recipe.TargetRange[1],
		recipe.HoldTime,
	)
	println(fmt.Sprintf("%d. %s(\"%s, %s\") → %s", rlt.session.stepId, rlt.GetName(), args.Dish, args.Doneness, responseStr))
	rlt.session.stepId++

	return responseStr, nil
}

func SelectProvider(llmProviderName llm.LLM) (llm.LLMProvider, error) {
	var llmProvider llm.LLMProvider
	var err error
	switch llmProviderName {
	case llm.OpenAI:
		llmProvider, err = llm.NewRemoteLLMProvider_GPT4o(string(recipeLookupToolSystemPrompt))
	case llm.Anthropic:
		llmProvider, err = llm.NewRemoteLLMProvider_ClaudeSonnet4(string(recipeLookupToolSystemPrompt))
	}
	return llmProvider, err
}

type recipeLookupToolValidator struct{}

func (v *recipeLookupToolValidator) validate(args *recipeLookupArgsDto) (isValid bool, err error) {
	if args.Dish == "" {
		return false, fmt.Errorf("invalid empty dish name")
	}

	if !donenessEnum.HasValue(args.Doneness) {
		return false, fmt.Errorf("invalid doneness level: %s. Available values: %v", args.Doneness, donenessEnum.GetValues())
	}

	return true, nil
}
