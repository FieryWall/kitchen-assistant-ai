package tools

import (
	"encoding/json"
	"fmt"
	"kitchenassistant/pkg/utils"
)

type CookingProfileSetTool struct {
	definition    []byte
	session       *SteakCookingSession
	toolValidator toolValidator[cookingProfileSetArgsDto]
}

func NewCookingProfileSetTool(session *SteakCookingSession) *CookingProfileSetTool {
	return &CookingProfileSetTool{
		definition:    cookingProfileSetToolDefinition,
		session:       session,
		toolValidator: &cookingProfileSetToolValidator{},
	}
}

func (cpst *CookingProfileSetTool) GetName() string { return "cooking_profile_set" }

func (cpst *CookingProfileSetTool) GetDefinition() []byte { return cpst.definition }

type SteakCut string

const (
	// Loin Cuts
	SCTenderloin  SteakCut = "tenderloin" // Filet Mignon
	SCStrip       SteakCut = "strip"      // New York Strip
	SCTBone       SteakCut = "t-bone"
	SCPorterhouse SteakCut = "porterhouse"
	SCSirloin     SteakCut = "sirloin"

	// Chuck and Plate Cuts (Flavorful)
	SCFlatIron SteakCut = "flat-iron"
	SCSkirt    SteakCut = "skirt"
	SCFlank    SteakCut = "flank"
	SCHanger   SteakCut = "hanger"

	// Other Cuts
	SCTriTip SteakCut = "tri-tip"
	SCRump   SteakCut = "rump" // Picanha
)

var steakCutsEnum = utils.NewEnum([]SteakCut{
	SCTenderloin,
	SCStrip,
	SCTBone,
	SCPorterhouse,
	SCSirloin,
	SCFlatIron,
	SCSkirt,
	SCFlank,
	SCHanger,
	SCTriTip,
	SCRump,
})

type steakDto struct {
	Cut       SteakCut `json:"cut"`
	Thickness float64  `json:"thickness"`
	Doneness  Doneness `json:"doneness"`
}

type temperatureDto struct {
	Target       uint `json:"target"`
	HoldDuration uint `json:"hold_duration"`
}

type heatPhaseDto struct {
	Level    HeatControlLevel `json:"level"`
	Duration uint             `json:"duration"`
}

type cookingProfileSetArgsDto struct {
	Steak       steakDto       `json:"steak"`
	Temperature temperatureDto `json:"temperature"`
	HeatPhases  []heatPhaseDto `json:"heat_phases"`
}

func (cpst *CookingProfileSetTool) Call(argsJson *[]byte) (string, error) {
	var args cookingProfileSetArgsDto
	if err := json.Unmarshal(*argsJson, &args); err != nil {
		return "", fmt.Errorf("error parsing CookingProfileSetTool arguments: %v", err)
	}

	isValid, err := cpst.toolValidator.validate(&args)
	if !isValid {
		return "", err
	}

	cpst.session.cut = args.Steak.Cut
	cpst.session.thickness = float32(args.Steak.Thickness)
	cpst.session.doneness = args.Steak.Doneness
	cpst.session.targetTemperature = int(args.Temperature.Target)
	cpst.session.holdTime = int(args.Temperature.HoldDuration) * 60
	cpst.session.targetRangeMin = cpst.session.targetTemperature - 5
	cpst.session.targetRangeMax = cpst.session.targetTemperature + 5

	response := fmt.Sprintf("Cooking profile set: %s steak, %.2f inches thick, %s doneness, target temp %d°F, hold time %d seconds",
		cpst.session.cut, cpst.session.thickness, cpst.session.doneness,
		cpst.session.targetTemperature, cpst.session.holdTime)
	println(fmt.Sprintf("%d. %s(...) → %s", cpst.session.stepId, cpst.GetName(), response))
	cpst.session.stepId++
	return response, nil
}

type cookingProfileSetToolValidator struct{}

func (v *cookingProfileSetToolValidator) validate(args *cookingProfileSetArgsDto) (isValid bool, err error) {
	if !steakCutsEnum.HasValue(args.Steak.Cut) {
		return false, fmt.Errorf("invalid steak cut: %s. Available values: %v", args.Steak.Cut, steakCutsEnum.GetValues())
	}
	if args.Steak.Thickness <= 0 {
		return false, fmt.Errorf("invalid steak thickness: %f. It should be greater than 0", args.Steak.Thickness)
	}
	if args.Steak.Thickness > 5.0 {
		return false, fmt.Errorf("invalid steak thickness: %f. It should be less than or equal to 5.0", args.Steak.Thickness)
	}
	if !donenessEnum.HasValue(args.Steak.Doneness) {
		return false, fmt.Errorf("invalid doneness level: %s. Available values: %v", args.Steak.Doneness, donenessEnum.GetValues())
	}
	if args.Temperature.Target < 100 || args.Temperature.Target > 200 {
		return false, fmt.Errorf("invalid target temperature: %d. It should be between 100 and 200", args.Temperature.Target)
	}
	if args.Temperature.HoldDuration > 120 {
		return false, fmt.Errorf("invalid hold duration: %d. It should be less than or equal to 120", args.Temperature.HoldDuration)
	}
	for _, phase := range args.HeatPhases {
		if !heatControlLevelsEnum.HasValue(phase.Level) {
			return false, fmt.Errorf("invalid heat control level in heat phases: %s. Available values: %v", phase.Level, heatControlLevelsEnum.GetValues())
		}
		if phase.Duration == 0 || phase.Duration > 120 {
			return false, fmt.Errorf("invalid heat phase duration: %d. It should be greater than 0 and less than or equal to 120", phase.Duration)
		}
	}
	return true, nil
}
