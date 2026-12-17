package catalog

import "encoding/json"

type rowCatalog struct {
	RoleFields       []string    `json:"role_fields"`
	PreferenceFields []string    `json:"preference_fields"`
	Choices          *[][]string `json:"choices,omitempty"`
	Roles            [][]any     `json:"roles"`
}

func encodeCatalog(source catalog, compact bool) ([]byte, error) {
	v1, err := json.Marshal(source)
	if err != nil || !compact {
		return v1, err
	}
	inline, err := encodeRows(source, false)
	if err != nil {
		return nil, err
	}
	indexed, err := encodeRows(source, true)
	if err != nil {
		return nil, err
	}
	return selectCatalogPayload(v1, inline, indexed), nil
}

func selectCatalogPayload(v1, inline, indexed []byte) []byte {
	// Estimate one token per four serialized bytes and require more than sixteen tokens of savings.
	const margin = 64
	best := inline
	if len(indexed) < len(inline) {
		best = indexed
	}
	if len(v1)-len(best) > margin {
		return best
	}
	return v1
}

func encodeRows(source catalog, indexed bool) ([]byte, error) {
	result := rowCatalog{
		RoleFields:       []string{"name", "preferences"},
		PreferenceFields: []string{"model"},
		Roles:            make([][]any, 0, len(source.Roles)),
	}
	var indices map[preference]int
	choices := make([][]string, 0)
	if indexed {
		result.RoleFields[1] = "choice_indices"
		result.Choices = &choices
		indices = make(map[preference]int)
	}
	var hasDescription, hasEffort bool
	for _, role := range source.Roles {
		var preferences [][]string
		var references []int
		if indexed {
			references = make([]int, 0, len(role.Preferences))
		} else {
			preferences = make([][]string, 0, len(role.Preferences))
		}
		for _, candidate := range role.Preferences {
			row := []string{candidate.Model}
			if candidate.Effort != "" {
				hasEffort = true
				row = append(row, candidate.Effort)
			}
			if indexed {
				index, exists := indices[candidate]
				if !exists {
					index = len(choices)
					indices[candidate] = index
					choices = append(choices, row)
				}
				references = append(references, index)
			} else {
				preferences = append(preferences, row)
			}
		}
		row := []any{role.Name, preferences}
		if indexed {
			row[1] = references
		}
		if role.Description != nil {
			hasDescription = true
			row = append(row, *role.Description)
		}
		result.Roles = append(result.Roles, row)
	}
	if hasDescription {
		result.RoleFields = append(result.RoleFields, "description")
	}
	if hasEffort {
		result.PreferenceFields = append(result.PreferenceFields, "effort")
	}
	return json.Marshal(result)
}
