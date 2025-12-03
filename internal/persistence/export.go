package persistence

import (
	"encoding/json"
	"fmt"
	"os"

	"example.com/decision-council/internal/models"
)

// ExportToJSON exports the current state to a JSON file for backup/debugging
func ExportToJSON(council *models.Council, filePath string) error {
	data, err := json.MarshalIndent(council, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal council state: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write JSON file: %w", err)
	}

	return nil
}

// LoadFromJSON loads council state from JSON file
func LoadFromJSON(filePath string) (*models.Council, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file does not exist: %s", filePath)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read JSON file: %w", err)
	}

	var council models.Council
	if err := json.Unmarshal(data, &council); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &council, nil
}
