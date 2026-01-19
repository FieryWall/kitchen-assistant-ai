package utils

import (
	"bufio"
	"os"
	"strings"
)

func AwaitUserInput() (userInput string, exit bool) {
	reader := bufio.NewReader(os.Stdin)
	userInput, _ = reader.ReadString('\n')
	userInput = userInput[:len(userInput)-1]

	trimmedInput := strings.TrimSpace(userInput)
	if trimmedInput == "exit" || trimmedInput == "quit" {
		return "", true
	}
	return userInput, false
}
