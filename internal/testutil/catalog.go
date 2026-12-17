package testutil

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

const ReadmeConfig = `
[providers.secondary]
enabled = false

[roles.backend-review]
description = "Review backend changes for regressions and broken contracts."
preferences = [
    { model = "secondary/reviewer", effort = "high" },
    { model = "primary/reasoner", effort = "xhigh" },
    { model = "local/reviewer" },
]

[roles.implementation]
preferences = [
    { model = "primary/reasoner", effort = "medium" },
]
`

const ExpectedCatalog = `{
  "roles": [
    {
      "name": "backend-review",
      "description": "Review backend changes for regressions and broken contracts.",
      "preferences": [
        { "model": "primary/reasoner", "effort": "xhigh" },
        { "model": "local/reviewer" }
      ]
    },
    {
      "name": "implementation",
      "preferences": [
        { "model": "primary/reasoner", "effort": "medium" }
      ]
    }
  ]
}`

func AssertCatalogJSON(t *testing.T, got, want string) {
	t.Helper()
	byName := func(text string) map[string]map[string]any {
		var payload struct {
			Roles []map[string]any `json:"roles"`
		}
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&payload); err != nil || !json.Valid([]byte(text)) || payload.Roles == nil {
			t.Fatalf("invalid catalog JSON %q: %v", text, err)
		}
		roles := make(map[string]map[string]any, len(payload.Roles))
		for _, entry := range payload.Roles {
			name, ok := entry["name"].(string)
			if !ok || roles[name] != nil {
				t.Fatalf("invalid or duplicate role name in %s", text)
			}
			roles[name] = entry
		}
		return roles
	}
	if !reflect.DeepEqual(byName(got), byName(want)) {
		t.Errorf("catalog = %s, want %s", got, want)
	}
}

// DecodeCatalogText follows the wire headers without using encoder types or catalog structs.
func DecodeCatalogText(t *testing.T, text string) map[string]any {
	t.Helper()
	var minified bytes.Buffer
	if err := json.Compact(&minified, []byte(text)); err != nil || minified.String() != text {
		t.Fatalf("invalid or non-minified JSON: %q (%v)", text, err)
	}

	var doc map[string]any
	if err := json.Unmarshal([]byte(text), &doc); err != nil {
		t.Fatal(err)
	}
	roleFields, compact := doc["role_fields"]
	if !compact {
		return doc
	}
	preferenceFields := doc["preference_fields"]
	choices, indexed := doc["choices"]
	var table []any
	if indexed {
		table = decodePositionalRows(t, preferenceFields, choices)
	}
	roles := decodePositionalRows(t, roleFields, doc["roles"])
	for _, value := range roles {
		role := value.(map[string]any)
		if !indexed {
			role["preferences"] = decodePositionalRows(t, preferenceFields, role["preferences"])
			continue
		}
		references, ok := role["choice_indices"].([]any)
		if !ok {
			t.Fatalf("invalid choice indices: %v", role["choice_indices"])
		}
		preferences := make([]any, 0, len(references))
		for _, reference := range references {
			index, ok := reference.(float64)
			if !ok || index < 0 || index >= float64(len(table)) || float64(int(index)) != index {
				t.Fatalf("invalid choice index: %v", reference)
			}
			preferences = append(preferences, table[int(index)])
		}
		delete(role, "choice_indices")
		role["preferences"] = preferences
	}
	return map[string]any{"roles": roles}
}

func decodePositionalRows(t *testing.T, fields, encoded any) []any {
	t.Helper()
	headers, headersOK := fields.([]any)
	rows, rowsOK := encoded.([]any)
	if !headersOK || !rowsOK {
		t.Fatalf("invalid fields or rows: %v, %v", fields, encoded)
	}
	decoded := make([]any, 0, len(rows))
	for _, encodedRow := range rows {
		row, ok := encodedRow.([]any)
		if !ok || len(row) > len(headers) {
			t.Fatalf("invalid positional row: %v", encodedRow)
		}
		object := make(map[string]any, len(row))
		for i, value := range row {
			name, ok := headers[i].(string)
			if !ok {
				t.Fatalf("invalid field name: %v", headers[i])
			}
			object[name] = value
		}
		decoded = append(decoded, object)
	}
	return decoded
}
