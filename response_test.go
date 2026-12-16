package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCatalogEncodingsRoundTrip(t *testing.T) {
	fixtures, err := filepath.Glob("testdata/compact/*.toml")
	if err != nil || len(fixtures) == 0 {
		t.Fatalf("find compact fixtures: %v (%d found)", err, len(fixtures))
	}
	fixtures = append(fixtures, "synod.example.toml")
	for _, fixture := range fixtures {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			source, err := os.ReadFile(fixture)
			if err != nil {
				t.Fatal(err)
			}
			catalog, err := parseCatalog(source)
			if err != nil {
				t.Fatal(err)
			}
			v1, err := encodeCatalog(catalog, false)
			if err != nil {
				t.Fatal(err)
			}
			want := decodeCatalogText(t, string(v1))
			adaptive, err := encodeCatalog(catalog, true)
			if err != nil {
				t.Fatal(err)
			}
			if got := decodeCatalogText(t, string(adaptive)); !reflect.DeepEqual(got, want) {
				t.Fatalf("adaptive decoded %#v, want %#v\nwire payload: %s", got, want, adaptive)
			}
			switch filepath.Base(fixture) {
			case "empty.toml", "small.toml":
				if !bytes.Equal(adaptive, v1) {
					t.Fatalf("expected v1 for small catalog, got %s", adaptive)
				}
			}
			for _, indexed := range []bool{false, true} {
				payload, err := encodeRows(catalog, indexed)
				if err != nil {
					t.Fatal(err)
				}
				if got := decodeCatalogText(t, string(payload)); !reflect.DeepEqual(got, want) {
					t.Fatalf("indexed=%v: decoded %#v, want %#v\nwire payload: %s", indexed, got, want, payload)
				}
			}
		})
	}
}

func TestCatalogRowLayout(t *testing.T) {
	mixed, err := loadFixtureRows("mixed-effort", true)
	if err != nil {
		t.Fatal(err)
	}
	var indexed struct {
		RoleFields       []string          `json:"role_fields"`
		PreferenceFields []string          `json:"preference_fields"`
		Choices          [][]string        `json:"choices"`
		Roles            []json.RawMessage `json:"roles"`
	}
	if err := json.Unmarshal(mixed, &indexed); err != nil {
		t.Fatal(err)
	}
	wantChoices := [][]string{{"team/a", "high"}, {"team/a"}, {"team/a", "low"}}
	if !reflect.DeepEqual(indexed.Choices, wantChoices) {
		t.Fatalf("choices = %v, want %v", indexed.Choices, wantChoices)
	}
	if !reflect.DeepEqual(indexed.RoleFields, []string{"name", "choice_indices", "description"}) ||
		!reflect.DeepEqual(indexed.PreferenceFields, []string{"model", "effort"}) {
		t.Fatalf("unexpected headers: %v and %v", indexed.RoleFields, indexed.PreferenceFields)
	}
	if len(indexed.Roles) != 6 ||
		string(indexed.Roles[0]) != `["analysis",[0,1,2,0],"Analyze requirements and trade-offs."]` ||
		string(indexed.Roles[1]) != `["architecture",[0,2,1,0],"Evaluate component boundaries and design options."]` {
		t.Fatalf("unexpected indexed rows: %s", mixed)
	}

	sparse, err := loadFixtureRows("sparse", false)
	if err != nil {
		t.Fatal(err)
	}
	if string(sparse) != `{"role_fields":["name","preferences"],"preference_fields":["model"],"roles":[["analysis",[]],["review",[["local/reviewer"]]],["testing",[]]]}` {
		t.Fatalf("unexpected sparse rows: %s", sparse)
	}
	disabled, err := loadFixtureRows("disabled-provider", false)
	if err != nil {
		t.Fatal(err)
	}
	if string(disabled) != `{"role_fields":["name","preferences","description"],"preference_fields":["model"],"roles":[["analysis",[]],["architecture",[["local/b"]],""],["implementation",[["local/c"]]],["research",[["local/d"]]],["review",[["local/e"]]],["testing",[["local/f"]]]]}` {
		t.Fatalf("unexpected rows after filtering: %s", disabled)
	}
	empty, err := loadFixtureRows("empty", true)
	if err != nil {
		t.Fatal(err)
	}
	if string(empty) != `{"role_fields":["name","choice_indices"],"preference_fields":["model"],"choices":[],"roles":[]}` {
		t.Fatalf("unexpected empty indexed catalog: %s", empty)
	}
}

func loadFixtureRows(name string, indexed bool) ([]byte, error) {
	catalog, err := loadConfigFixture(filepath.Join("testdata", "compact", name+".toml"))
	if err != nil {
		return nil, err
	}
	return encodeRows(catalog, indexed)
}

func loadConfigFixture(path string) (catalog, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return catalog{}, err
	}
	return parseCatalog(source)
}

func TestCatalogPayloadSelection(t *testing.T) {
	for _, test := range []struct {
		name      string
		lengths   [3]int
		wantIndex int
	}{
		{"v1 tie", [3]int{100, 100, 110}, 0},
		{"uncertain savings", [3]int{100, 36, 80}, 0},
		{"inline clears margin", [3]int{100, 35, 80}, 1},
		{"compact tie favors inline", [3]int{100, 30, 30}, 1},
		{"indexed clears margin", [3]int{100, 85, 35}, 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidates := make([][]byte, len(test.lengths))
			for i, length := range test.lengths {
				candidates[i] = bytes.Repeat([]byte{byte('a' + i)}, length)
			}
			if got := selectCatalogPayload(candidates[0], candidates[1], candidates[2]); !bytes.Equal(got, candidates[test.wantIndex]) {
				t.Fatalf("selected %q, want %q", got, candidates[test.wantIndex])
			}
		})
	}
}

// decodeCatalogText follows the wire headers without using encoder types or catalog structs.
func decodeCatalogText(t *testing.T, text string) map[string]any {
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
