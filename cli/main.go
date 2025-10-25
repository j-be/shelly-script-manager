package main

import (
	"flag"
	"log"

	"github.com/j-be/shelly-script-manager-cli/internal/config"
	"github.com/j-be/shelly-script-manager-cli/internal/renderer"
	"github.com/j-be/shelly-script-manager-cli/internal/shelly"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Process each host's scripts
	for host, hostConfig := range cfg {
		log.Printf("### Host %s", host)
		virtualComponentManager, err := shelly.NewVirtualComponentManager(host)
		if err != nil {
			log.Printf("## Failed to initialize virtual component manager for host %s: %v", host, err)
			continue
		}
		for _, vc := range hostConfig.VirtualComponents {
			log.Printf("## Ensuring virtual component '%s' exists on %s", vc.Name, host)
			if err := virtualComponentManager.ApplyVirtualComponent(vc.Name, vc.Type, vc.View); err != nil {
				log.Printf("## Failed to apply virtual component %s to host %s: %v", vc.Name, host, err)
			} else {
				log.Printf("## Successfully ensured virtual component %s exists on host %s", vc.Name, host)
			}
		}

		scriptManager, err := shelly.NewScriptManager(host)
		if err != nil {
			log.Printf("## Failed to initialize script manager for host %s: %v", host, err)
			continue
		}

		virtualComponentMap := virtualComponentManager.GetVirtualComponentMapping()
		for _, script := range hostConfig.Scripts {
			log.Printf("## Deploying '%s' to %s", script.Template, host)
			rendered, err := renderer.RenderTemplate(script.Template, script.Values, virtualComponentMap)
			if err != nil {
				log.Printf("## Failed to render template %s for host %s: %v", script.Template, host, err)
			} else if err := scriptManager.ApplyScript(script.Name, rendered, script.Run); err != nil {
				log.Printf("## Failed to apply script %s to host %s: %v", script.Name, host, err)
			} else {
				log.Printf("## Successfully deployed script %s to host %s", script.Name, host)
			}
		}
	}
}
