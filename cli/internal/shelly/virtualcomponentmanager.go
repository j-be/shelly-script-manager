package shelly

import (
	"fmt"
	"log"
	"strings"
)

type VirtualComponentManager struct {
	host              string
	VirtualComponents map[string]string
}

func NewVirtualComponentManager(host string) (*VirtualComponentManager, error) {
	// Get existing virtualComponents
	virtualComponents, err := listVirtualComponents(host)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize script manager: %w", err)
	}

	// Create map of scripts
	scriptsMap := make(map[string]string)
	for _, virtualComponent := range virtualComponents {
		scriptsMap[virtualComponent.Config.Name] = virtualComponent.Key
	}

	return &VirtualComponentManager{
		host:              host,
		VirtualComponents: scriptsMap,
	}, nil
}

// ApplyScript creates or updates a script with the given name and code
func (sm *VirtualComponentManager) ApplyVirtualComponent(name string) error {
	// Check if script exists
	virtualComponentKey, exists := sm.VirtualComponents[name]

	// If script doesn't exist, create it
	if exists {
		log.Printf("VirtualComponent already exists: %s", name)
		return nil
	}

	// Create it
	var err error
	if virtualComponentKey, err = virtualComponentCreate(sm.host, name); err != nil {
		return fmt.Errorf("failed to create script %s: %w", name, err)
	}
	sm.VirtualComponents[name] = virtualComponentKey

	return nil
}

func listVirtualComponents(host string) ([]Component, error) {
	scripts, err := getAllComponents(host, func(c Component) bool {
		return !strings.HasPrefix(c.Key, "boolean:")
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get components: %v", err)
	}

	return scripts, nil
}
