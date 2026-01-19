package tools

import _ "embed"

//go:embed cookingprofileset.json
var cookingProfileSetToolDefinition []byte

//go:embed thermometerread.json
var thermometerReadToolDefinition []byte

//go:embed timerset.json
var timerSetToolDefinition []byte

//go:embed heatcontrol.json
var heatControlToolDefinition []byte

//go:embed flipsteak.json
var flipSteakToolDefinition []byte

//go:embed recipelookup.json
var recipeLookupToolDefinition []byte

//go:embed recipelookupsystemprompt.md
var recipeLookupToolSystemPrompt []byte
