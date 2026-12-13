package tools

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
)

type WriteInput struct {
	FilePath string `json:"file_path"`
	Content  string `json:"content"`
}

type WriteTool struct{}

func (w WriteTool) Name() string {
	return "write_file"
}

func (w WriteTool) Description() string {
	return "Write content to a file"
}

func (w WriteTool) ParametersSchema() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"file_path", "content"},
		"properties": map[string]any{
			"file_path": map[string]any{
				"type":        "string",
				"description": "The path to the file to read",
			},
			"content": map[string]any{
				"type":        "string",
				"description": "The content to write to the file",
			},
		},
	}
}

func (w WriteTool) Execute(input json.RawMessage) (string, error) {

	var params WriteInput

	if err := json.Unmarshal(input, &params); err != nil {
		return "", fmt.Errorf("invalid input: %w", err)
	}

	if !fileExists(params.FilePath) {
		file, err := os.Create("example.txt")
		if err != nil {
			panic("Unable to create a new resource")
		}
		defer func(file *os.File) {
			err := file.Close()
			if err != nil {
				panic("Unable to close created resource")
			}
		}(file)
	}

	err := os.WriteFile(params.FilePath, []byte(params.Content), 0644)
	if err != nil {
		log.Fatal(err)
	}

	return params.Content, nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}
