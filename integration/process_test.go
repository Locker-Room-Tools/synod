package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/Locker-Room-Tools/synod/internal/testutil"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const reloadSuffix = ".synod-reload"
const projectConfig = "[roles.project]\npreferences = [{model='local/project'}]\n"
const projectCatalog = `{"roles":[{"name":"project","preferences":[{"model":"local/project"}]}]}`
const editedConfig = "[roles.edited]\npreferences = []\n"
const editedCatalog = `{"roles":[{"name":"edited","preferences":[]}]}`

func TestSynodProcess(t *testing.T) {
	t.Chdir("..")
	binary := filepath.Join(t.TempDir(), "synod")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "./cmd/synod")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build Synod: %v\n%s", err, output)
	}

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "home")
	project := filepath.Join(root, "project")
	defaultPath := filepath.Join(home, ".config", "synod", "synod.toml")
	overridePath := filepath.Join(project, "prefs.toml")
	testutil.WriteFile(t, filepath.Join(project, "synod.toml"), projectConfig, 0o400)

	command := func(home string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(t.Context(), binary, args...)
		cmd.Dir = project
		cmd.Env = []string{"HOME=" + home, "USERPROFILE=" + home, "TMPDIR=" + root, "TEMP=" + root, "TMP=" + root}
		return cmd
	}

	t.Run("redirected help stays plain", func(t *testing.T) {
		cmd := command(home, "--help")
		cmd.Env = append(cmd.Env, "TERM=xterm-256color", "LANG=en_US.UTF-8")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		stdout, err := cmd.Output()
		if err != nil || len(stdout) != 0 || !strings.HasPrefix(stderr.String(), "Usage: synod ") ||
			strings.ContainsAny(stderr.String(), "\x1b█▀▄") {
			t.Fatalf("unexpected help: stdout %q, stderr %q, error %v", stdout, stderr.String(), err)
		}
	})

	assertStartupFailure := func(t *testing.T, cmd *exec.Cmd, path, detail string) {
		t.Helper()
		before := snapshotTree(t, root)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		stdout, err := cmd.Output()
		var exitError *exec.ExitError
		if !errors.As(err, &exitError) || len(stdout) != 0 {
			t.Errorf("want unsuccessful exit with empty stdout, got %v and %q", err, stdout)
		}
		if (!strings.Contains(stderr.String(), path) && !strings.Contains(stderr.String(), strconv.Quote(path))) ||
			!strings.Contains(stderr.String(), detail) {
			t.Errorf("stderr = %q, want path %q and detail %q", &stderr, path, detail)
		}
		if strings.Contains(stderr.String(), "private comment") {
			t.Errorf("stderr exposed configuration contents: %q", &stderr)
		}
		if !reflect.DeepEqual(before, snapshotTree(t, root)) {
			t.Error("startup failure created or modified files")
		}
	}

	t.Run("config path without reading or creating files", func(t *testing.T) {
		before := snapshotTree(t, root)
		for _, test := range []struct {
			home string
			args []string
			want string
		}{
			{home, nil, defaultPath},
			{"", []string{"--config", "./prefs.toml"}, overridePath},
			{"", []string{"--config", defaultPath}, defaultPath},
		} {
			out, err := command(test.home, append([]string{"config", "path"}, test.args...)...).CombinedOutput()
			if err != nil || string(out) != test.want+"\n" {
				t.Fatalf("config path %v returned %q, %v, want %q", test.args, out, err, test.want)
			}
		}
		if !reflect.DeepEqual(before, snapshotTree(t, root)) {
			t.Error("config path modified files")
		}
		assertStartupFailure(t, command(home, "config", "edit"), "config path", "usage")
		assertStartupFailure(t, command(home, "config", "path", "--config="), "configuration path", "empty")
	})

	t.Run("development version without configuration", func(t *testing.T) {
		output, err := command(home, "version").CombinedOutput()
		if err != nil || strings.TrimSpace(string(output)) != "dev" {
			t.Fatalf("version exit = %v, output = %q", err, output)
		}
		output, err = command(home, "update").CombinedOutput()
		if err == nil || !strings.Contains(string(output), "installed stable release") {
			t.Fatalf("expected development update refusal, got %v and %q", err, output)
		}
	})

	t.Run("missing default", func(t *testing.T) {
		assertStartupFailure(t, command(home), defaultPath, "read configuration")
	})

	testutil.WriteFile(t, defaultPath, testutil.ReadmeConfig, 0o400)

	t.Run("missing override", func(t *testing.T) {
		assertStartupFailure(t, command(home, "--config", "missing.toml"), "missing.toml", "read configuration")
	})

	t.Run("unreadable configuration", func(t *testing.T) {
		path := filepath.Join(project, "directory.toml")
		if err := os.Mkdir(path, 0o700); err != nil {
			t.Fatal(err)
		}
		assertStartupFailure(t, command(home, "--config", path), path, "read configuration")
	})

	t.Run("permission denied", func(t *testing.T) {
		path := filepath.Join(project, "unreadable.toml")
		testutil.WriteFile(t, path, testutil.ReadmeConfig, 0)
		if _, err := os.ReadFile(path); !errors.Is(err, fs.ErrPermission) {
			t.Skip("process can read files without read permissions")
		}
		assertStartupFailure(t, command(home, "--config", path), path, "permission denied")
	})

	t.Run("malformed configuration", func(t *testing.T) {
		path := filepath.Join(project, "malformed.toml")
		testutil.WriteFile(t, path, "roles = [ # private comment\n", 0o400)
		assertStartupFailure(t, command(home, "--config", path), path, "invalid TOML")
	})

	t.Run("invalid configuration", func(t *testing.T) {
		path := filepath.Join(project, "invalid.toml")
		testutil.WriteFile(t, path, "[roles.review]\npreferences = [{model='a/b'}, {model='a/c', effort=1}]", 0o400)
		assertStartupFailure(t, command(home, "--config", path), path, `role "review", entry 2: effort`)
	})

	t.Run("default tool discovery and calls", func(t *testing.T) {
		ctx, session := testutil.StartClient(t, command(home))
		guidance := session.InitializeResult().Instructions
		if !strings.Contains(guidance, "synod_roles") || !strings.Contains(guidance, "never authorizes") {
			t.Fatalf("missing delegation guidance: %q", guidance)
		}
		listCatalogTool(t, ctx, session)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), testutil.ExpectedCatalog)
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "synod_roles",
			Arguments: map[string]string{"role": "backend-review"},
		})
		if err == nil && !result.IsError {
			t.Fatalf("unexpected success for extra arguments: %+v", result)
		}
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), testutil.ExpectedCatalog)
	})

	t.Run("compact discovery and reload", func(t *testing.T) {
		compactHome := filepath.Join(root, "compact-home")
		configPath := filepath.Join(compactHome, ".config", "synod", "synod.toml")
		reordered, err := os.ReadFile(filepath.Join("testdata", "compact", "reordered.toml"))
		if err != nil {
			t.Fatal(err)
		}
		example, err := os.ReadFile("synod.example.toml")
		if err != nil {
			t.Fatal(err)
		}
		testutil.WriteFile(t, configPath, string(reordered), 0o600)
		ctx, session := testutil.StartClient(t, command(compactHome, "--compact"))
		defaultCtx, defaultSession := testutil.StartClient(t, command(compactHome))
		compactDescription := listCatalogTool(t, ctx, session).Description
		defaultDescription := listCatalogTool(t, defaultCtx, defaultSession).Description
		if !strings.Contains(compactDescription, "choice_indices") ||
			defaultDescription != "Read the configured roles and their ordered model preferences." {
			t.Fatalf("unexpected descriptions: compact %q, default %q", compactDescription, defaultDescription)
		}
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "synod_roles",
			Arguments: map[string]string{"format": "indexed"},
		})
		if err == nil && !result.IsError {
			t.Fatalf("unexpected success for format argument: %+v", result)
		}

		original := testutil.CallCatalog(t, ctx, session)
		v1 := testutil.CallCatalog(t, defaultCtx, defaultSession)
		if !strings.Contains(original, `"choices":`) || strings.Contains(v1, `"role_fields":`) {
			t.Fatalf("expected indexed and v1 catalogs, got %s and %s", original, v1)
		}
		if !reflect.DeepEqual(testutil.DecodeCatalogText(t, original), testutil.DecodeCatalogText(t, v1)) {
			t.Fatalf("indexed and v1 differ: %s and %s", original, v1)
		}

		testutil.WriteFile(t, configPath, "[roles.invalid]\npreferences = [{model=42}]", 0o600)
		assertStartupFailure(t, command(compactHome, "reload"), configPath, "model")
		if got := testutil.CallCatalog(t, ctx, session); got != original {
			t.Fatalf("rejected reload changed indexed response to %s", got)
		}

		testutil.WriteFile(t, configPath, string(example), 0o600)
		if got := testutil.CallCatalog(t, ctx, session); got != original {
			t.Fatalf("unsignaled edit changed indexed response to %s", got)
		}
		runReload(t, command(compactHome, "reload"))
		testutil.WriteFile(t, configPath, string(reordered), 0o600)
		assertReloadError(t, ctx, session)

		testutil.WriteFile(t, configPath, string(example), 0o600)
		runReload(t, command(compactHome, "reload"))
		inline := testutil.CallCatalog(t, ctx, session)
		v1 = testutil.CallCatalog(t, defaultCtx, defaultSession)
		if !strings.Contains(inline, `"role_fields":["name","preferences"`) ||
			strings.Contains(inline, `"choices":`) || strings.Contains(v1, `"role_fields":`) {
			t.Fatalf("expected inline and v1 catalogs, got %s and %s", inline, v1)
		}
		if !reflect.DeepEqual(testutil.DecodeCatalogText(t, inline), testutil.DecodeCatalogText(t, v1)) {
			t.Fatalf("inline and v1 differ: %s and %s", inline, v1)
		}
		if got := testutil.CallCatalog(t, ctx, session); got != inline {
			t.Fatalf("repeated response = %s, want identical inline response %s", got, inline)
		}
	})

	t.Run("absolute override without home", func(t *testing.T) {
		ctx, session := testutil.StartClient(t, command("", "--config", filepath.Join(project, "synod.toml")))
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), projectCatalog)
	})

	testutil.WriteFile(t, overridePath, projectConfig, 0o400)
	afterEdit := snapshotTree(t, root)
	t.Run("snapshot through two calls", func(t *testing.T) {
		before := snapshotTree(t, root)
		ctx, session := testutil.StartClient(t, command(home, "--config", "./prefs.toml"))
		first := testutil.CallCatalog(t, ctx, session)
		testutil.AssertCatalogJSON(t, first, projectCatalog)
		if !reflect.DeepEqual(before, snapshotTree(t, root)) {
			t.Error("first catalog call created or modified files")
		}

		if err := os.Chmod(overridePath, 0o600); err != nil {
			t.Fatal(err)
		}
		testutil.WriteFile(t, overridePath, editedConfig, 0o600)
		if err := os.Chmod(overridePath, 0o400); err != nil {
			t.Fatal(err)
		}
		afterEdit = snapshotTree(t, root)

		if second := testutil.CallCatalog(t, ctx, session); second != first {
			t.Errorf("live catalog changed after edit: first %s, second %s", first, second)
		}
	})
	if !reflect.DeepEqual(afterEdit, snapshotTree(t, root)) {
		t.Error("serving the catalog created or modified files")
	}

	t.Run("edit visible after restart", func(t *testing.T) {
		ctx, session := testutil.StartClient(t, command(home, "--config", "./prefs.toml"))
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), editedCatalog)
	})
	if !reflect.DeepEqual(afterEdit, snapshotTree(t, root)) {
		t.Error("restart created or modified files")
	}

	t.Run("explicit reload", func(t *testing.T) {
		shared := filepath.Join(project, "shared.toml")
		testutil.WriteFile(t, shared, projectConfig, 0o600)
		firstCtx, first := testutil.StartClient(t, command(home, "--config", "./shared.toml"))
		secondCtx, second := testutil.StartClient(t, command("", "--config", shared))
		independentCtx, independent := testutil.StartClient(t, command(home))

		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, firstCtx, first), projectCatalog)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, secondCtx, second), projectCatalog)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, independentCtx, independent), testutil.ExpectedCatalog)

		testutil.WriteFile(t, shared, editedConfig, 0o600)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, firstCtx, first), projectCatalog)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, secondCtx, second), projectCatalog)
		before := snapshotTree(t, root)
		runReload(t, command(home, "reload", "--config", "shared.toml"))
		after := snapshotTree(t, root)
		const sharedMarker = "project/shared.toml" + reloadSuffix
		if _, ok := after[sharedMarker]; !ok {
			t.Fatal("reload did not write the marker")
		}
		delete(after, sharedMarker)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("reload changed files besides the marker")
		}
		info, err := os.Stat(shared + reloadSuffix)
		if err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			t.Errorf("reload marker permissions = %o, want a private file", info.Mode().Perm())
		}

		t.Run("concurrent calls see the refreshed catalog", func(t *testing.T) {
			t.Run("first", func(t *testing.T) {
				t.Parallel()
				testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, firstCtx, first), editedCatalog)
			})
			t.Run("second", func(t *testing.T) {
				t.Parallel()
				testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, firstCtx, first), editedCatalog)
			})
			t.Run("other process", func(t *testing.T) {
				t.Parallel()
				testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, secondCtx, second), editedCatalog)
			})
		})
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, independentCtx, independent), testutil.ExpectedCatalog)

		testutil.WriteFile(t, shared, "[updates]\ninterval = '0s'", 0o600)
		assertStartupFailure(t, command(home, "reload", "--config", "shared.toml"), "shared.toml", "updates.interval")
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, firstCtx, first), editedCatalog)

		testutil.WriteFile(t, shared, "[roles.invalid]\npreferences = [{model=42}]", 0o600)
		assertStartupFailure(t, command(home, "reload", "--config", "shared.toml"), "shared.toml", "model")
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, firstCtx, first), editedCatalog)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, secondCtx, second), editedCatalog)

		testutil.WriteFile(t, shared, projectConfig, 0o600)
		runReload(t, command("", "reload", "--config", shared))
		testutil.WriteFile(t, shared, editedConfig, 0o600)
		assertReloadError(t, firstCtx, first)
		assertReloadError(t, secondCtx, second)
		runReload(t, command(home, "reload", "--config", "shared.toml"))
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, firstCtx, first), editedCatalog)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, secondCtx, second), editedCatalog)

		testutil.WriteFile(t, shared, projectConfig, 0o600)
		laterCtx, later := testutil.StartClient(t, command(home, "--config", "shared.toml"))
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, laterCtx, later), projectCatalog)
		testutil.WriteFile(t, shared, editedConfig, 0o600)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, laterCtx, later), projectCatalog)
		runReload(t, command(home, "reload", "--config", "shared.toml"))
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, laterCtx, later), editedCatalog)

		if err := os.Chmod(defaultPath, 0o600); err != nil {
			t.Fatal(err)
		}
		testutil.WriteFile(t, defaultPath, projectConfig, 0o600)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, independentCtx, independent), testutil.ExpectedCatalog)
		runReload(t, command(home, "reload"))
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, independentCtx, independent), projectCatalog)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, firstCtx, first), editedCatalog)
	})

	t.Run("unrelated file at marker path", func(t *testing.T) {
		path := overridePath + reloadSuffix
		runReload(t, command(home, "reload", "--config", "./prefs.toml"))
		marker, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		testutil.WriteFile(t, path, strings.Repeat("x", len(marker)), 0o600)
		ctx, session := testutil.StartClient(t, command(home, "--config", "./prefs.toml"))
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), editedCatalog)
		assertStartupFailure(t, command(home, "reload", "--config", "./prefs.toml"), "prefs.toml"+reloadSuffix, "is not a Synod reload marker")
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(overridePath, path); err != nil {
			t.Skipf("cannot create symlink: %v", err)
		}
		assertStartupFailure(t, command(home, "reload", "--config", "./prefs.toml"), "prefs.toml"+reloadSuffix, "is not a Synod reload marker")
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), editedCatalog)
		if link, err := os.Readlink(path); err != nil || link != overridePath {
			t.Errorf("existing symlink changed: %q, %v", link, err)
		}
	})
}

func listCatalogTool(t *testing.T, ctx context.Context, session *mcp.ClientSession) *mcp.Tool {
	t.Helper()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 1 {
		t.Fatalf("tools = %v, want exactly one", tools.Tools)
	}
	tool := tools.Tools[0]
	if tool.Name != "synod_roles" || tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
		t.Fatalf("want read-only synod_roles, got %+v", tool)
	}
	schema, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(schema, &fields); err != nil {
		t.Fatal(err)
	}
	if len(fields) != 2 || fields["type"] != "object" || fields["additionalProperties"] != false || tool.OutputSchema != nil {
		t.Fatalf("unexpected tool schemas: input %s, output %v", schema, tool.OutputSchema)
	}
	return tool
}

func snapshotTree(t *testing.T, root string) map[string]string {
	t.Helper()
	entries := make(map[string]string)
	tree := os.DirFS(root)
	err := fs.WalkDir(tree, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			entries[path+"/"] = ""
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		data, err := fs.ReadFile(tree, path)
		if err != nil && !errors.Is(err, fs.ErrPermission) {
			return err
		}
		entries[path] = info.Mode().String() + " " + info.ModTime().String() + "\n" + string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func runReload(t *testing.T, command *exec.Cmd) {
	t.Helper()
	output, err := command.CombinedOutput()
	if err != nil || len(output) != 0 {
		t.Fatalf("reload exit = %v, output = %q", err, output)
	}
}

func assertReloadError(t *testing.T, ctx context.Context, session *mcp.ClientSession) {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "synod_roles",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError || len(result.Content) != 1 || result.StructuredContent != nil {
		t.Fatalf("want a single error text item, got %+v", result)
	}
	item, ok := result.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(item.Text, "changed since reload") {
		t.Errorf("want a refresh error diagnostic, got %+v", result.Content[0])
	}
}
