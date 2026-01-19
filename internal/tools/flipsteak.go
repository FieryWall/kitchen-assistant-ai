package tools

import "fmt"

type FlipSteakTool struct {
	definition []byte
	session    *SteakCookingSession
}

func NewFlipSteakTool(session *SteakCookingSession) *FlipSteakTool {
	return &FlipSteakTool{
		definition: flipSteakToolDefinition,
		session:    session,
	}
}

func (fst *FlipSteakTool) GetName() string { return "flip_steak" }

func (fst *FlipSteakTool) GetDefinition() []byte { return fst.definition }

func (fst *FlipSteakTool) Call(argsJson *[]byte) (string, error) {
	response := fmt.Sprintf("Steak flipped to other side at %d seconds", fst.session.currentTime)
	println(fmt.Sprintf("%d. %s() → %s", fst.session.stepId, fst.GetName(), response))
	fst.session.stepId++
	return response, nil
}
