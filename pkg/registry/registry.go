package registry

import "fmt"

type Tool interface {
	GetName() string
	GetDefinition() []byte
}

type SyncTool interface {
	Tool
	Call(argsJson *[]byte) (string, error)
}

type AsyncTool interface {
	Tool
	Call(argsJson *[]byte) (<-chan ToolCallResult, error)
}

type ToolCallResult struct {
	ToolCallId string
	Result     string
	Error      error
}

type ToolRegistry struct {
	tools map[string]Tool
}

func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools: make(map[string]Tool),
	}
}

func (tr *ToolRegistry) Register(tool Tool) {
	tr.tools[tool.GetName()] = tool
}

func (tr *ToolRegistry) GetDefinitions() *[][]byte {
	definitions := make([][]byte, len(tr.tools))
	i := 0
	for _, tool := range tr.tools {
		definitions[i] = tool.GetDefinition()
		i++
	}
	return &definitions
}

func (tr *ToolRegistry) CallTool(name string, argsJson *[]byte) (<-chan ToolCallResult, error) {
	tool, exists := tr.tools[name]
	if !exists {
		return nil, fmt.Errorf("tool not found: %s", name)
	}

	asyncTool, isAsync := tool.(AsyncTool)
	if isAsync {
		return asyncTool.Call(argsJson)
	}

	syncTool, isSync := tool.(SyncTool)
	if !isSync {
		return nil, fmt.Errorf("tool %s does not implement SyncTool or AsyncTool interface", name)
	}

	return wrapSyncTool(syncTool, argsJson), nil
}

func wrapSyncTool(st SyncTool, argsJson *[]byte) <-chan ToolCallResult {
	result, err := st.Call(argsJson) // Synchronous call

	resultChan := make(chan ToolCallResult, 1)
	resultChan <- ToolCallResult{Result: result, Error: err}
	close(resultChan)

	return resultChan
}
