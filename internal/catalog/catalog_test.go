package catalog

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Locker-Room-Tools/synod/internal/testutil"
)

func TestUpdateSettings(t *testing.T) {
	for _, tt := range []struct {
		config string
		want   time.Duration
	}{
		{"", 0},
		{"[updates]\ninterval = '1h'", 0},
		{"[updates]\nenabled = false", 0},
		{"[updates]\nenabled = true", 24 * time.Hour},
		{"[updates]\nenabled = true\ninterval = '1h30m'", 90 * time.Minute},
	} {
		c, err := parseCatalog([]byte(tt.config))
		if err != nil || c.updateInterval != tt.want {
			t.Fatalf("%q: interval %s, error %v", tt.config, c.updateInterval, err)
		}
		for _, compact := range []bool{false, true} {
			data, err := encodeCatalog(c, compact)
			if err != nil || string(data) != `{"roles":[]}` {
				t.Fatalf("unexpected payload %s: %v", data, err)
			}
		}
	}
	for _, cfg := range []string{"updates = true", "updates.auto = true", "updates.enabled = 1", "updates.interval = 42", "updates.interval = 'bad'", "updates.interval = '0s'", "updates.interval = '-1h'"} {
		if _, err := parseCatalog([]byte(cfg)); err == nil || !strings.Contains(err.Error(), "updates") {
			t.Errorf("expected updates error for %q, got %v", cfg, err)
		}
	}
}

func TestInvalidCatalog(t *testing.T) {
	tests := []struct {
		name, config string
		diagnostic   []string
	}{
		{"syntax", "roles = [", []string{"invalid TOML", "line 1", "column"}},
		{"unknown section", "[role]\n", []string{"top level", "unknown field", "role"}},
		{"roles type", "roles = true", []string{"roles", "table"}},
		{"role type", "[roles]\nreview = []", []string{"review", "table"}},
		{"blank role", "[roles.' ']\npreferences = []", []string{"role", "nonblank"}},
		{"missing preferences", "[roles.review]", []string{"review", "preferences", "required"}},
		{"preferences type", "[roles.review]\npreferences = {}", []string{"review", "preferences", "array"}},
		{"description type", "[roles.review]\npreferences = []\ndescription = 9", []string{"review", "description", "string"}},
		{"wrong field case", "[roles.review]\nPreferences = []", []string{"review", "unknown field", "Preferences"}},
		{"providers type", "providers = []", []string{"providers", "table"}},
		{"provider type", "[providers]\nteam = false", []string{"team", "table"}},
		{"blank provider", "[providers.' ']", []string{"provider", "nonblank"}},
		{"slash in provider", "[providers.'team/extra']", []string{"team/extra", "slash"}},
		{"unknown provider field", "[providers.team]\nenable = false", []string{"team", "unknown field", "enable"}},
		{"enabled type", "[providers.team]\nenabled = 'false'", []string{"team", "enabled", "boolean"}},
		{"entry type", "[roles.review]\npreferences = [{model='team/a'}, 'team/b']", []string{"review", "entry 2", "table"}},
		{"unknown entry field", "[roles.review]\npreferences = [{model='team/a', level='low'}]", []string{"review", "entry 1", "unknown field", "level"}},
		{"missing model", "[roles.review]\npreferences = [{}]", []string{"review", "entry 1", "model"}},
		{"model type", "[roles.review]\npreferences = [{model=false}]", []string{"review", "entry 1", "model"}},
		{"no model separator", "[roles.review]\npreferences = [{model='solver'}]", []string{"review", "entry 1", "model"}},
		{"missing model provider", "[roles.review]\npreferences = [{model='/solver'}]", []string{"review", "entry 1", "model"}},
		{"missing model identifier", "[roles.review]\npreferences = [{model='team/'}]", []string{"review", "entry 1", "model"}},
		{"blank model provider", "[roles.review]\npreferences = [{model=' /solver'}]", []string{"review", "entry 1", "model"}},
		{"blank model identifier", "[roles.review]\npreferences = [{model='team/ '}]", []string{"review", "entry 1", "model"}},
		{"blank effort", "[roles.review]\npreferences = [{model='team/a', effort=' '}]", []string{"review", "entry 1", "effort"}},
		{"invalid disabled effort", `
[providers.team]
enabled = false
[roles.analysis]
preferences = [{model='local/a'}]
[roles.review]
preferences = [{model='local/a'}, {model='team/a', effort=2}]
`, []string{"review", "entry 2", "effort", "nonblank string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCatalog([]byte(tt.config))
			if err == nil || got.Roles != nil {
				t.Fatalf("want error and no catalog, got %+v and %v", got, err)
			}
			for _, part := range tt.diagnostic {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("error %q is missing %q", err, part)
				}
			}
		})
	}
}

func TestCatalogPreferences(t *testing.T) {
	got := catalogJSON(t, `
[providers.team]
enabled = false
[providers.local]
[providers.Team]
enabled = true

[roles." custom-review "]
description = ""
preferences = [
    { model = "team/a" },
    { model = "team-plus/a" },
    { model = "Team/a" },
    { model = "local/a", effort = " deep " },
    { model = "local/a", effort = "fast" },
    { model = "new-lab/family/model-v2" },
]
[roles.testing]
preferences = [{ model = "team/a" }, { model = "local/a" }]
[roles.exhausted]
preferences = [{ model = "team/a" }]
[roles.empty]
preferences = []
`)
	want := `{"roles":[{"name":" custom-review ","description":"","preferences":[{"model":"team-plus/a"},{"model":"Team/a"},{"model":"local/a","effort":" deep "},{"model":"local/a","effort":"fast"},{"model":"new-lab/family/model-v2"}]},{"name":"empty","preferences":[]},{"name":"exhausted","preferences":[]},{"name":"testing","preferences":[{"model":"local/a"}]}]}`
	if got != want {
		t.Errorf("catalog = %s, want %s", got, want)
	}
	if got := catalogJSON(t, "[providers.team]"); got != `{"roles":[]}` {
		t.Errorf("empty catalog = %s", got)
	}
}

func TestPreferenceArrayTables(t *testing.T) {
	got := catalogJSON(t, `
[[roles.review.preferences]]
model = "local/a"
[[roles.review.preferences]]
model = "local/b"
`)
	want := `{"roles":[{"name":"review","preferences":[{"model":"local/a"},{"model":"local/b"}]}]}`
	if got != want {
		t.Errorf("catalog = %s, want %s", got, want)
	}
}

func TestReadmeCatalog(t *testing.T) {
	testutil.AssertCatalogJSON(t, catalogJSON(t, testutil.ReadmeConfig), testutil.ExpectedCatalog)
}

func TestExampleConfiguration(t *testing.T) {
	data, err := os.ReadFile("../../synod.example.toml")
	if err != nil {
		t.Fatal(err)
	}
	config := string(data)
	for _, tt := range []struct {
		config string
		names  []string
	}{
		{config, []string{"analysis", "architecture", "implementation", "research", "review", "testing"}},
		{
			strings.Replace(strings.SplitN(config, "[roles.testing]", 2)[0], "[roles.review]", "[roles.backend-review]", 1),
			[]string{"analysis", "architecture", "backend-review", "implementation", "research"},
		},
	} {
		got, err := parseCatalog([]byte(tt.config))
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, role := range got.Roles {
			names = append(names, role.Name)
		}
		slices.Sort(names)
		if !slices.Equal(names, tt.names) {
			t.Errorf("roles = %q, want %q", names, tt.names)
		}
	}
}

func catalogJSON(t *testing.T, data string) string {
	t.Helper()
	got, err := parseCatalog([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}
