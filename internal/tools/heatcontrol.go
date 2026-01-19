package tools

import (
	"encoding/json"
	"fmt"
)

type HeatControlTool struct {
	definition    []byte
	session       *SteakCookingSession
	toolValidator toolValidator[heatControlArgsDto]
}

func NewHeatControlTool(session *SteakCookingSession) *HeatControlTool {
	return &HeatControlTool{
		definition:    heatControlToolDefinition,
		session:       session,
		toolValidator: &heatControlToolValidator{},
	}
}

func (hct *HeatControlTool) GetName() string { return "heat_control" }

func (hct *HeatControlTool) GetDefinition() []byte { return hct.definition }

type heatControlArgsDto struct {
	Level HeatControlLevel `json:"level"`
}

func (hct *HeatControlTool) Call(argsJson *[]byte) (string, error) {
	var args heatControlArgsDto
	if err := json.Unmarshal(*argsJson, &args); err != nil {
		return "", fmt.Errorf("error parsing HeatControlTool arguments: %v", err)
	}

	isValid, err := hct.toolValidator.validate(&args)
	if !isValid {
		return "", err
	}

	hct.session.heat = args.Level

	response := fmt.Sprintf("Heat set to %s", hct.session.heat)
	println(fmt.Sprintf("%d. %s(\"%s\") → %s", hct.session.stepId, hct.GetName(), args.Level, response))
	hct.session.stepId++
	return response, nil
}

type heatControlToolValidator struct{}

func (v *heatControlToolValidator) validate(args *heatControlArgsDto) (isValid bool, err error) {
	if !heatControlLevelsEnum.HasValue(args.Level) {
		return false, fmt.Errorf("invalid heat control level: %s. Available values: %v", args.Level, heatControlLevelsEnum.GetValues())
	}
	return true, nil
}
