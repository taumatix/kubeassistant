// Command generate derives kubeassistant's platform surface from
// homeassistant-go.
//
// Run it through `make generate-platforms`, which resolves homeassistant-go's
// location.
package main

import (
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/taumatix/kubeassistant/internal/generate"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	var (
		haGoPath      string
		output        string
		configsOutput string
		packageName   string
	)
	flag.StringVar(&haGoPath, "homeassistant-go", "../homeassistant-go",
		"path to the homeassistant-go module source")
	flag.StringVar(&output, "out", "api/v1/zz_generated_platforms.go",
		"file to write the platform enum to")
	flag.StringVar(&configsOutput, "configs-out", "api/v1/zz_generated_domain_configs.go",
		"file to write the per-domain configuration types to")
	flag.StringVar(&packageName, "package", "v1", "package name for the generated API files")
	flag.Parse()

	domains, err := generate.LoadDomains(haGoPath)
	if err != nil {
		return err
	}

	platforms, err := generate.EmitPlatforms(packageName, domains)
	if err != nil {
		return err
	}
	if err := os.WriteFile(output, platforms, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", output, err)
	}

	configs, err := generate.EmitDomainConfigs(packageName, domains)
	if err != nil {
		return err
	}
	if err := os.WriteFile(configsOutput, configs, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", configsOutput, err)
	}

	report(domains, output, configsOutput)
	return nil
}

// report prints what was generated, and what could not be, so a field Home
// Assistant supports and kubeassistant cannot express is visible rather than
// silently missing.
func report(domains []generate.Domain, platformsPath, configsPath string) {
	controllable, fields, dropped := 0, 0, 0
	droppedNames := map[string]bool{}
	for _, domain := range domains {
		if domain.Controllable() {
			controllable++
		}
		fields += len(domain.Fields)
		for _, field := range generate.DroppedFields(domain) {
			dropped++
			droppedNames[field.JSONName] = true
		}
	}

	fmt.Printf("wrote %s: %d domains, %d controllable\n", platformsPath, len(domains), controllable)
	fmt.Printf("wrote %s: %d of %d fields\n", configsPath, fields-dropped, fields)
	if dropped > 0 {
		names := make([]string, 0, len(droppedNames))
		for name := range droppedNames {
			names = append(names, name)
		}
		sort.Strings(names)
		fmt.Printf("  %d field instances not expressible in a typed schema: %s\n",
			dropped, strings.Join(names, ", "))
	}
}
