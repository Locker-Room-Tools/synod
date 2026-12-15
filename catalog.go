package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type catalog struct {
	Roles []role `json:"roles"`
}

type role struct {
	Name        string       `json:"name"`
	Description *string      `json:"description,omitempty"`
	Preferences []preference `json:"preferences"`
}

type preference struct {
	Model  string `json:"model"`
	Effort string `json:"effort,omitempty"`
}

func readConfig(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read configuration %q: %w", path, err)
	}
	return data, nil
}

func decodeConfig(path string, data []byte) (catalog, error) {
	result, err := parseCatalog(data)
	if err != nil {
		return catalog{}, fmt.Errorf("configuration %q: %w", path, err)
	}
	return result, nil
}

func parseCatalog(data []byte) (catalog, error) {
	// Check the decoded keys exactly and retain preference positions for diagnostics.
	var document map[string]any
	if err := toml.Unmarshal(data, &document); err != nil {
		var syntax *toml.DecodeError
		if errors.As(err, &syntax) {
			line, column := syntax.Position()
			return catalog{}, fmt.Errorf("invalid TOML at line %d, column %d", line, column)
		}
		return catalog{}, errors.New("invalid TOML")
	}
	if err := checkFields(document, "top level", "providers", "roles"); err != nil {
		return catalog{}, err
	}

	disabled, err := disabledProviders(document["providers"])
	if err != nil {
		return catalog{}, err
	}
	roleTables, ok := document["roles"].(map[string]any)
	if !ok && document["roles"] != nil {
		return catalog{}, errors.New("roles must be a table")
	}

	result := catalog{Roles: make([]role, 0, len(roleTables))}
	for _, name := range slices.Sorted(maps.Keys(roleTables)) {
		entry, err := parseRole(name, roleTables[name])
		if err != nil {
			return catalog{}, err
		}
		result.Roles = append(result.Roles, entry)
	}

	for i := range result.Roles {
		entry := &result.Roles[i]
		entry.Preferences = slices.DeleteFunc(entry.Preferences, func(candidate preference) bool {
			provider, _, _ := strings.Cut(candidate.Model, "/")
			return disabled[provider]
		})
	}
	return result, nil
}

func disabledProviders(value any) (map[string]bool, error) {
	providerTables, ok := value.(map[string]any)
	if !ok && value != nil {
		return nil, errors.New("providers must be a table")
	}

	disabled := make(map[string]bool)
	for name, value := range providerTables {
		location := fmt.Sprintf("provider %q", name)
		if strings.TrimSpace(name) == "" || strings.Contains(name, "/") {
			return nil, fmt.Errorf("%s name must be nonblank and contain no slash", location)
		}

		fields, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s must be a table", location)
		}
		if err := checkFields(fields, location, "enabled"); err != nil {
			return nil, err
		}
		if value, present := fields["enabled"]; present {
			enabled, ok := value.(bool)
			if !ok {
				return nil, fmt.Errorf("%s: enabled must be a boolean", location)
			}
			disabled[name] = !enabled
		}
	}
	return disabled, nil
}

func parseRole(name string, value any) (role, error) {
	location := fmt.Sprintf("role %q", name)
	if strings.TrimSpace(name) == "" {
		return role{}, fmt.Errorf("%s name must be nonblank", location)
	}
	fields, ok := value.(map[string]any)
	if !ok {
		return role{}, fmt.Errorf("%s must be a table", location)
	}
	if err := checkFields(fields, location, "description", "preferences"); err != nil {
		return role{}, err
	}

	result := role{Name: name}
	if value, present := fields["description"]; present {
		description, ok := value.(string)
		if !ok {
			return role{}, fmt.Errorf("%s: description must be a string", location)
		}
		result.Description = &description
	}
	values, ok := fields["preferences"].([]any)
	if !ok {
		return role{}, fmt.Errorf("%s: preferences is required and must be an array", location)
	}
	result.Preferences = make([]preference, 0, len(values))
	for i, value := range values {
		candidate, err := parsePreference(value, fmt.Sprintf("%s, entry %d", location, i+1))
		if err != nil {
			return role{}, err
		}
		result.Preferences = append(result.Preferences, candidate)
	}
	return result, nil
}

func parsePreference(value any, location string) (preference, error) {
	fields, ok := value.(map[string]any)
	if !ok {
		return preference{}, fmt.Errorf("%s: preferences entry must be a table", location)
	}
	if err := checkFields(fields, location, "model", "effort"); err != nil {
		return preference{}, err
	}

	model, ok := fields["model"].(string)
	provider, identifier, hasSlash := strings.Cut(model, "/")
	if !ok || !hasSlash || strings.TrimSpace(provider) == "" || strings.TrimSpace(identifier) == "" {
		return preference{}, fmt.Errorf("%s: model must be a string in provider/model form with both parts nonblank", location)
	}

	candidate := preference{Model: model}
	if value, present := fields["effort"]; present {
		effort, ok := value.(string)
		if !ok || strings.TrimSpace(effort) == "" {
			return preference{}, fmt.Errorf("%s: effort must be a nonblank string", location)
		}
		candidate.Effort = effort
	}
	return candidate, nil
}

func checkFields(fields map[string]any, location string, allowed ...string) error {
	for field := range fields {
		if !slices.Contains(allowed, field) {
			return fmt.Errorf("%s: unknown field %q", location, field)
		}
	}
	return nil
}
