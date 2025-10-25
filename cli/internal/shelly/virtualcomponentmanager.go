package shelly

import (
	"fmt"
	"log"
	"strings"
)

type VirtualComponentManager struct {
	host              string
	virtualComponents map[string]Component
}

func NewVirtualComponentManager(host string) (*VirtualComponentManager, error) {
	manager := VirtualComponentManager{
		host: host,
	}
	err := manager.refreshVirtualComponentMap()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize virtual component manager: %w", err)
	}

	return &manager, nil
}

// ApplyScript creates or updates a script with the given name and code
func (vcm *VirtualComponentManager) ApplyVirtualComponent(name string, componentType string, view string) error {
	// Check if script exists
	virtualComponent, exists := vcm.virtualComponents[name]

	// If script doesn't exist, create it
	if exists {
		if matches(virtualComponent, componentType, view) {
			log.Printf("VirtualComponent '%s' already exists", name)
			return nil
		} else {
			log.Printf("VirtualComponent '%s' exists but does not match desired type/view. Deleting and recreating.", name)
			virtualComponentDelete(vcm.host, virtualComponent.Key)
		}
	}

	// Create it
	_, err := virtualComponentCreate(vcm.host, name, componentType, view)
	if err != nil {
		return fmt.Errorf("failed to create script %s: %w", name, err)
	}
	vcm.refreshVirtualComponentMap()
	if err != nil {
		return fmt.Errorf("failed to refresh virtual components after creation: %w", err)
	}

	return nil
}

func (vcm *VirtualComponentManager) GetVirtualComponentMapping() map[string]string {
	mapping := make(map[string]string)
	for name, component := range vcm.virtualComponents {
		mapping[name] = component.Key
	}
	return mapping
}

func (vcm *VirtualComponentManager) refreshVirtualComponentMap() error {
	virtualComponents, err := listVirtualComponents(vcm.host)
	if err != nil {
		return fmt.Errorf("failed to initialize script manager: %w", err)
	}

	// Create map of scripts
	componentsMap := make(map[string]Component)
	for _, virtualComponent := range virtualComponents {
		componentsMap[virtualComponent.Config.Name] = virtualComponent
	}

	vcm.virtualComponents = componentsMap

	return nil
}

func listVirtualComponents(host string) ([]Component, error) {
	scripts, err := getAllComponents(host, func(c Component) bool {
		return !strings.HasPrefix(c.Key, "boolean:") &&
			!strings.HasPrefix(c.Key, "number:") &&
			!strings.HasPrefix(c.Key, "text:") &&
			!strings.HasPrefix(c.Key, "enum:") &&
			!strings.HasPrefix(c.Key, "group:") &&
			!strings.HasPrefix(c.Key, "button:")
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get components: %v", err)
	}

	return scripts, nil
}

func matches(virtualComponent Component, componentType string, view string) bool {
	return strings.HasPrefix(virtualComponent.Key, componentType+":") &&
		virtualComponent.Config.Meta.UI.View == view
}
