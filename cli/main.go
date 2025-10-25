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
		scriptManager, err := shelly.NewScriptManager(host)
		if err != nil {
			log.Printf("## Failed to initialize script manager for host %s: %v", host, err)
			continue
		}
		for _, script := range hostConfig.Scripts {
			log.Printf("## Deploying '%s' to %s", script.Template, host)
			rendered, err := renderer.RenderTemplate(script.Template, script.Values)
			if err != nil {
				log.Printf("## Failed to render template %s for host %s: %v", script.Template, host, err)
			} else if err := scriptManager.ApplyScript(script.Name, rendered); err != nil {
				log.Printf("## Failed to apply script %s to host %s: %v", script.Name, host, err)
			} else {
				log.Printf("## Successfully deployed script %s to host %s", script.Name, host)
			}
		}
	}
}
