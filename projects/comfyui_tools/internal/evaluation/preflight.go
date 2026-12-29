package evaluation

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
)

// offerQuery resolves the shared search policy before the run can contact Vast.ai.
func offerQuery(path string, configuration configuration) (map[string]any, error) {
	var defaults struct {
		// Filters contains predicates common to all rental modes.
		Filters map[string]any `json:"filters"`
		// Orders maps each session mode to Vast.ai field and direction pairs.
		Orders map[string][][]string `json:"orders"`
	}
	if err := readJSON(path, &defaults); err != nil {
		return nil, fmt.Errorf("read shared offer defaults: %w", err)
	}
	mode, set := os.LookupEnv("TF_VAR_rental_mode")
	if !set {
		mode = "short"
	}
	order := defaults.Orders[mode]
	if len(order) == 0 {
		return nil, fmt.Errorf("TF_VAR_rental_mode must be short or long-running")
	}
	query := defaults.Filters
	for _, name := range []string{"datacenter", "verified"} {
		predicate, ok := query[name].(map[string]any)
		if !ok || predicate["eq"] != true {
			return nil, fmt.Errorf("shared offer declaration must require %s", name)
		}
	}
	query["order"] = order
	if configuration.MinimumReliability != nil {
		if *configuration.MinimumReliability == 0 {
			delete(query, "reliability")
		} else {
			query["reliability"] = map[string]any{"gte": *configuration.MinimumReliability}
		}
	}
	return query, nil
}

// prepareRentals compiles every local input before any allocation is possible.
func prepareRentals(ctx context.Context, options Options, configuration configuration, profiles registry, query map[string]any, directory string, huggingface string) ([]preparedRental, error) {
	if profiles.TLS.Backend == "" || profiles.TLS.Role == "" || profiles.TLS.CommonName == "" || profiles.TLS.Seconds <= 0 {
		return nil, fmt.Errorf("missing rental certificate settings")
	}
	var rentals []preparedRental
	for _, selection := range groupRentals(configuration.Jobs) {
		model, found := profiles.Models[selection.ModelProfile]
		if !found {
			return nil, fmt.Errorf("unknown model profile %q", selection.ModelProfile)
		}
		hardware, found := profiles.Hardware[selection.HardwareProfile]
		if !found || hardware.MinimumVRAM < 32 || hardware.Disk <= 0 || hardware.MaximumPrice <= 0 {
			return nil, fmt.Errorf("rental %q has missing or invalid hardware limits", selection.ID)
		}
		for _, workload := range selection.Jobs {
			if err := validateWorkload(options, workload, model); err != nil {
				return nil, fmt.Errorf("validate workload %q: %w", workload.ID, err)
			}
		}
		startup, err := prepareStartup(ctx, options, profiles, selection.ModelProfile, filepath.Join(directory, "render-"+selection.ID), huggingface)
		if err != nil {
			return nil, fmt.Errorf("compile rental %q provisioning: %w", selection.ID, err)
		}
		// Workers add hardware predicates to their own top-level query.
		rentals = append(rentals, preparedRental{issuer: profiles.TLS, rental: selection, hardware: hardware, startup: startup, query: maps.Clone(query)})
	}
	return rentals, nil
}

// Check validates real packaged inputs with a dummy publisher token and no API client.
func Check(ctx context.Context, options Options) error {
	configuration, err := loadConfiguration(options.Configuration, options.Groups)
	if err != nil {
		return fmt.Errorf("configure offline check: %w", err)
	}
	if len(configuration.Jobs) == 0 {
		return fmt.Errorf("evaluation matrix requires at least one workload")
	}
	var profiles registry
	if err := readJSON(options.Profiles, &profiles); err != nil {
		return fmt.Errorf("read offline profiles: %w", err)
	}
	if err := os.MkdirAll(options.Output, 0o700); err != nil {
		return fmt.Errorf("create offline output: %w", err)
	}
	query, err := offerQuery(options.OfferDefaults, configuration)
	if err != nil {
		return fmt.Errorf("check evaluation offers: %w", err)
	}
	rentals, err := prepareRentals(ctx, options, configuration, profiles, query, options.Output, "offline")
	if err != nil {
		return fmt.Errorf("validate packaged evals: %w", err)
	}
	var summaries []map[string]any
	for _, prepared := range rentals {
		summaries = append(summaries, map[string]any{"rental": prepared.rental, "startup_bytes": 0, "docker_options_bytes": len(prepared.startup.options), "limit_bytes": 16384})
	}
	if err := writeJSON(filepath.Join(options.Output, "configuration-check.json"), map[string]any{"rentals": summaries, "workloads": configuration.Jobs, "live_operations": 0, "gpu_acceptance": false}); err != nil {
		return fmt.Errorf("save configuration check: %w", err)
	}
	return nil
}
