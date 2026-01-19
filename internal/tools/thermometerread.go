package tools

import (
	"fmt"
)

type ThermometerReadTool struct {
	definition []byte
	session    *SteakCookingSession
}

func NewThermometerReadTool(session *SteakCookingSession) *ThermometerReadTool {
	return &ThermometerReadTool{
		definition: thermometerReadToolDefinition,
		session:    session,
	}
}

func (tt *ThermometerReadTool) GetName() string { return "thermometer_read" }

func (tt *ThermometerReadTool) GetDefinition() []byte { return tt.definition }

func (tt *ThermometerReadTool) Call(_ *[]byte) (string, error) {
	response := fmt.Sprintf("{\"temperature\": %d, \"unit\": \"%s\"}",
		tt.session.temperature,
		tt.session.unit,
	)
	println(fmt.Sprintf("%d. %s() → %s", tt.session.stepId, tt.GetName(), response))
	tt.session.stepId++
	return response, nil
}
