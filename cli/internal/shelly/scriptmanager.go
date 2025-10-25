package shelly

import (
	"bytes"
	"fmt"
	"log"
	"strings"
)

type ScriptManager struct {
	host    string
	scripts map[string]Script
}

type Script struct {
	Id      int
	Running bool
}

func NewScriptManager(host string) (*ScriptManager, error) {
	// Get existing scripts
	scripts, err := listScripts(host)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize script manager: %w", err)
	}

	// Create map of scripts
	scriptsMap := make(map[string]Script)
	for _, script := range scripts {
		scriptsMap[script.Config.Name] = Script{
			Id:      script.Config.Id,
			Running: script.Status.Running != nil && *script.Status.Running,
		}
	}

	return &ScriptManager{
		host:    host,
		scripts: scriptsMap,
	}, nil
}

// ApplyScript creates or updates a script with the given name and code
func (sm *ScriptManager) ApplyScript(name string, code *bytes.Buffer, run bool) error {
	// Check if script exists
	script, exists := sm.scripts[name]

	// If script doesn't exist, create it
	if !exists {
		log.Printf("Creating new script: %s", name)

		scriptId, err := scriptCreate(sm.host, name)
		if err != nil {
			return fmt.Errorf("failed to create script %s: %w", name, err)
		}
		script = Script{
			Id:      scriptId,
			Running: false,
		}
		sm.scripts[name] = script
	} else if script.Running {
		log.Printf("Stopping running script: %s", name)
		if err := scriptSetRunning(sm.host, script.Id, false); err != nil {
			return fmt.Errorf("failed to stop script %s: %w", name, err)
		}
	}

	// Update it
	log.Printf("Updating existing script: %s", name)
	if err := scriptPutCode(sm.host, script.Id, code); err != nil {
		return fmt.Errorf("failed to update script %s: %w", name, err)
	}
	if err := scriptEnabled(sm.host, script.Id, run); err != nil {
		return fmt.Errorf("failed to enable script %s: %w", name, err)
	}

	// Restart the script if it was running before
	if run {
		log.Printf("Starting script: %s", name)
		if err := scriptSetRunning(sm.host, script.Id, true); err != nil {
			return fmt.Errorf("failed to restart script %s: %w", name, err)
		}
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
