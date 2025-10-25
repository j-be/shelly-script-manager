package shelly

import (
	"bytes"
	"fmt"
	"log"
	"strings"
)

type ScriptManager struct {
	host    string
	scripts map[string]int
}

func NewScriptManager(host string) (*ScriptManager, error) {
	// Get existing scripts
	scripts, err := listScripts(host)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize script manager: %w", err)
	}

	// Create map of scripts
	scriptsMap := make(map[string]int)
	for _, script := range scripts {
		scriptsMap[script.Config.Name] = script.Config.Id
	}

	return &ScriptManager{
		host:    host,
		scripts: scriptsMap,
	}, nil
}

// ApplyScript creates or updates a script with the given name and code
func (sm *ScriptManager) ApplyScript(name string, code *bytes.Buffer) error {
	// Check if script exists
	scriptId, exists := sm.scripts[name]

	// If script doesn't exist, create it
	if !exists {
		log.Printf("Creating new script: %s", name)
		var err error
		if scriptId, err = scriptCreate(sm.host, name); err != nil {
			return fmt.Errorf("failed to create script %s: %w", name, err)
		}
		sm.scripts[name] = scriptId
	}

	// Update it
	log.Printf("Updating existing script: %s", name)
	if err := scriptPutCode(sm.host, scriptId, code); err != nil {
		return fmt.Errorf("failed to update script %s: %w", name, err)
	}

	return nil
}

func listScripts(host string) ([]Component, error) {
	scripts, err := getAllComponents(host, func(c Component) bool {
		return !strings.HasPrefix(c.Key, "script:")
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get components: %v", err)
	}

	return scripts, nil
}
