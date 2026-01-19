package tools

import (
	"fmt"
	"kitchenassistant/pkg/utils"
)

type Enum interface {
	IsValid() bool
}

type HeatControlLevel string

const (
	HCOff    HeatControlLevel = "off"
	HCLow    HeatControlLevel = "low"
	HCMedium HeatControlLevel = "medium"
	HCHigh   HeatControlLevel = "high"
	HCSear   HeatControlLevel = "sear"
	HCRest   HeatControlLevel = "rest"
)

var heatControlLevelsEnum = utils.NewEnum([]HeatControlLevel{HCOff, HCLow, HCMedium, HCHigh, HCSear, HCRest})

type Doneness string

const (
	DNRare       Doneness = "rare"
	DNMediumRare Doneness = "medium-rare"
	DNMedium     Doneness = "medium"
	DNMediumWell Doneness = "medium-well"
	DNWellDone   Doneness = "well-done"
)

var donenessEnum = utils.NewEnum([]Doneness{DNRare, DNMediumRare, DNMedium, DNMediumWell, DNWellDone})

type SteakCookingSession struct {
	// consts
	targetTemperature int
	targetRangeMin    int
	targetRangeMax    int
	holdTime          int
	doneness          Doneness
	cut               SteakCut
	thickness         float32 // in inches

	// dynamics
	currentTime int // in seconds
	stepId      int

	// controls
	checkAfter  int // in minutes
	heat        HeatControlLevel
	temperature int
	unit        string // "F" or "C"
}

func (s *SteakCookingSession) PassTime() {
	if s.checkAfter > 0 {
		println(fmt.Sprintf("%d minutes later", s.checkAfter))
	}

	s.currentTime += s.checkAfter * 60

	// Simulate temperature change based on heat level
	switch s.heat {
	case HCOff, HCRest:
		s.temperature -= s.checkAfter * 1
	case HCLow:
		s.temperature += s.checkAfter * 2
	case HCMedium:
		s.temperature += s.checkAfter * 4
	case HCHigh:
		s.temperature += s.checkAfter * 6
	case HCSear:
		// Assuming HCSear is the most intense, using a higher multiplier
		s.temperature += s.checkAfter * 8
	}

	if s.temperature < 70 {
		s.temperature = 70 // ambient temperature
	}

	s.checkAfter = 0
}

func NewSteakCookingSession() *SteakCookingSession {
	return &SteakCookingSession{
		currentTime: 0,
		stepId:      0,
		temperature: 70,
		unit:        "F",
		heat:        HCOff,
		checkAfter:  0,
	}
}

func (s *SteakCookingSession) GetCurrentTime() int {
	return s.currentTime
}

func (s *SteakCookingSession) GetTimeout() int {
	return s.checkAfter
}

func (s *SteakCookingSession) GetHeat() HeatControlLevel {
	return s.heat
}

func (s *SteakCookingSession) GetTemperature() int {
	return s.temperature
}

func (s *SteakCookingSession) GetUnit() string {
	return s.unit
}
