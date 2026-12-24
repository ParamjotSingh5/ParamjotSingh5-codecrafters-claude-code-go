package tools

import (
	"encoding/json"
	"fmt"
	"log"
	"os/exec"
)

type BashInput struct {
	Command string `json:"command"`
}

type BashTool struct{}

func (b BashTool) Name() string {
	return "bash"
}

func (b BashTool) Description() string {
	return "Execute a shell command"
}

func (b BashTool) ParametersSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"command"},
		"properties": map[string]any{
			"command": map[string]any{
				"type":        "string",
				"description": "The command to execute",
			},
		},
	}
}

func (b BashTool) Execute(input json.RawMessage) (string, error) {
	var params BashInput

	if err := json.Unmarshal(input, &params); err != nil {
		return "", fmt.Errorf("invalid input: %w", err)
	}

	// bash -c lets the command use pipes, &&, redirects and globs.
	// cmd.Dir is not set, so the command runs in the program's working directory.

	log.Printf("Command to execute: %s", params.Command)

	out, err := exec.Command("bash", "-c", params.Command).CombinedOutput()

	if err != nil {
		return "", err
	}

	return string(out), nil
}
