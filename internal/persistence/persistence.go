package persistence

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"example.com/decision-council/internal/models"
)

// PersistenceBackend is the interface for state persistence
type PersistenceBackend interface {
	Load() (*models.Council, error)
	Save(council *models.Council) error
	Close() error
}

type StateManager struct {
	filePath string
}

func NewStateManager(filePath string) *StateManager {
	return &StateManager{filePath: filePath}
}

func (sm *StateManager) Load() (*models.Council, error) {
	if _, err := os.Stat(sm.filePath); os.IsNotExist(err) {
		return &models.Council{
			CouncilMembers: []models.CouncilMember{},
			History:        []models.DecisionRecord{},
		}, nil
	}

	data, err := os.ReadFile(sm.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var council models.Council
	if err := json.Unmarshal(data, &council); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	return &council, nil
}

func (sm *StateManager) Save(council *models.Council) error {
	dir := filepath.Dir(sm.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	data, err := json.MarshalIndent(council, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal council state: %w", err)
	}

	if err := os.WriteFile(sm.filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}

func (sm *StateManager) FileExists() bool {
	_, err := os.Stat(sm.filePath)
	return err == nil
}

func (sm *StateManager) Close() error {
	return nil
}
