package main

import (
	"flag"
	"kitchenassistant/internal/agents"
	"kitchenassistant/pkg/llm"
	"kitchenassistant/pkg/utils"
)

func main() {
	utils.VerboseLogging = *flag.Bool("v", false, "Show verbose output (default: false)")

	var llmProviderName string
	flag.StringVar(&llmProviderName, "l", "openai", "LLM Provider: 'openai' or 'anthropic'")
	flag.Parse()

	err := agents.NewThermometerAgent().Run(llm.LLM(llmProviderName))
	if err != nil {
		println("[Error] " + err.Error())
	}
}
