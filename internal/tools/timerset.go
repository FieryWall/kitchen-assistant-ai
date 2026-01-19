package tools

import (
	"encoding/json"
	"fmt"
)

type TimerSetTool struct {
	definition []byte
	session    *SteakCookingSession
	validator  toolValidator[timerSetArgsDto]
}

func NewTimerSetTool(session *SteakCookingSession) *TimerSetTool {
	return &TimerSetTool{
		definition: timerSetToolDefinition,
		session:    session,
		validator:  &timerSetToolValidator{},
	}
}

func (tt *TimerSetTool) GetName() string { return "timer_set" }

func (tt *TimerSetTool) GetDefinition() []byte { return tt.definition }

type timerSetArgsDto struct {
	Minutes uint `json:"minutes"`
}

func (tt *TimerSetTool) Call(argsJson *[]byte) (string, error) {
	var args timerSetArgsDto
	if err := json.Unmarshal(*argsJson, &args); err != nil {
		return "", fmt.Errorf("error parsing TimerSetTool arguments: %v", err)
	}

	isValid, err := tt.validator.validate(&args)
	if !isValid {
		return "", err
	}

	tt.session.checkAfter = int(args.Minutes)

	response := fmt.Sprintf("Timer set for %d minutes", tt.session.checkAfter)
	println(fmt.Sprintf("%d. %s(%d) → %s", tt.session.stepId, tt.GetName(), args.Minutes, response))
	tt.session.stepId++
	return response, nil
}

type timerSetToolValidator struct{}

func (v *timerSetToolValidator) validate(args *timerSetArgsDto) (isValid bool, err error) {
	if args.Minutes >= 240 { // 4 hours max
		return false, fmt.Errorf("invalid timer minutes: %d. It should be less than 240", args.Minutes)
	}
	return true, nil
}
