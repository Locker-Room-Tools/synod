package main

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
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const projectConfig = "[roles.project]\npreferences = [{model='local/project'}]\n"
const projectCatalog = `{"roles":[{"name":"project","preferences":[{"model":"local/project"}]}]}`
const editedConfig = "[roles.edited]\npreferences = []\n"
const editedCatalog = `{"roles":[{"name":"edited","preferences":[]}]}`

func TestSynodProcess(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "synod")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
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
	writeConfig(t, filepath.Join(project, "synod.toml"), projectConfig, 0o400)

	command := func(home string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(t.Context(), binary, args...)
		cmd.Dir = project
		cmd.Env = []string{"HOME=" + home, "USERPROFILE=" + home, "TMPDIR=" + root, "TEMP=" + root, "TMP=" + root}
		return cmd
	}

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

	writeConfig(t, defaultPath, readmeConfig, 0o400)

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
		writeConfig(t, path, readmeConfig, 0)
		if _, err := os.ReadFile(path); !errors.Is(err, fs.ErrPermission) {
			t.Skip("process can read files without read permissions")
		}
		assertStartupFailure(t, command(home, "--config", path), path, "permission denied")
	})

	t.Run("malformed configuration", func(t *testing.T) {
		path := filepath.Join(project, "malformed.toml")
		writeConfig(t, path, "roles = [ # private comment\n", 0o400)
		assertStartupFailure(t, command(home, "--config", path), path, "invalid TOML")
	})

	t.Run("invalid configuration", func(t *testing.T) {
		path := filepath.Join(project, "invalid.toml")
		writeConfig(t, path, "[roles.review]\npreferences = [{model='a/b'}, {model='a/c', effort=1}]", 0o400)
		assertStartupFailure(t, command(home, "--config", path), path, `role "review", entry 2: effort`)
	})

	t.Run("default tool discovery and calls", func(t *testing.T) {
		ctx, session := startClient(t, command(home))
		guidance := session.InitializeResult().Instructions
		if !strings.Contains(guidance, "synod_roles") || !strings.Contains(guidance, "never authorizes") {
			t.Fatalf("missing delegation guidance: %q", guidance)
		}
		listCatalogTool(t, ctx, session)
		assertCatalogJSON(t, callCatalog(t, ctx, session), roadmapCatalog)
		result, err := session.CallTool(ctx, &mcp.CallToolParams{
			Name:      "synod_roles",
			Arguments: map[string]string{"role": "backend-review"},
		})
		if err == nil && !result.IsError {
			t.Fatalf("unexpected success for extra arguments: %+v", result)
		}
		assertCatalogJSON(t, callCatalog(t, ctx, session), roadmapCatalog)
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
		writeConfig(t, configPath, string(reordered), 0o600)
		ctx, session := startClient(t, command(compactHome, "--compact"))
		defaultCtx, defaultSession := startClient(t, command(compactHome))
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

		original := callCatalog(t, ctx, session)
		v1 := callCatalog(t, defaultCtx, defaultSession)
		if !strings.Contains(original, `"choices":`) || strings.Contains(v1, `"role_fields":`) {
			t.Fatalf("expected indexed and v1 catalogs, got %s and %s", original, v1)
		}
		if !reflect.DeepEqual(decodeCatalogText(t, original), decodeCatalogText(t, v1)) {
			t.Fatalf("indexed and v1 differ: %s and %s", original, v1)
		}

		writeConfig(t, configPath, "[roles.invalid]\npreferences = [{model=42}]", 0o600)
		assertStartupFailure(t, command(compactHome, "reload"), configPath, "model")
		if got := callCatalog(t, ctx, session); got != original {
			t.Fatalf("rejected reload changed indexed response to %s", got)
		}

		writeConfig(t, configPath, string(example), 0o600)
		if got := callCatalog(t, ctx, session); got != original {
			t.Fatalf("unsignaled edit changed indexed response to %s", got)
		}
		runReload(t, command(compactHome, "reload"))
		writeConfig(t, configPath, string(reordered), 0o600)
		assertReloadError(t, ctx, session)

		writeConfig(t, configPath, string(example), 0o600)
		runReload(t, command(compactHome, "reload"))
		inline := callCatalog(t, ctx, session)
		v1 = callCatalog(t, defaultCtx, defaultSession)
		if !strings.Contains(inline, `"role_fields":["name","preferences"`) ||
			strings.Contains(inline, `"choices":`) || strings.Contains(v1, `"role_fields":`) {
			t.Fatalf("expected inline and v1 catalogs, got %s and %s", inline, v1)
		}
		if !reflect.DeepEqual(decodeCatalogText(t, inline), decodeCatalogText(t, v1)) {
			t.Fatalf("inline and v1 differ: %s and %s", inline, v1)
		}
		if got := callCatalog(t, ctx, session); got != inline {
			t.Fatalf("repeated response = %s, want identical inline response %s", got, inline)
		}
	})

	t.Run("absolute override without home", func(t *testing.T) {
		ctx, session := startClient(t, command("", "--config", filepath.Join(project, "synod.toml")))
		assertCatalogJSON(t, callCatalog(t, ctx, session), projectCatalog)
	})

	writeConfig(t, overridePath, projectConfig, 0o400)
	afterEdit := snapshotTree(t, root)
	t.Run("snapshot through two calls", func(t *testing.T) {
		before := snapshotTree(t, root)
		ctx, session := startClient(t, command(home, "--config", "./prefs.toml"))
		first := callCatalog(t, ctx, session)
		assertCatalogJSON(t, first, projectCatalog)
		if !reflect.DeepEqual(before, snapshotTree(t, root)) {
			t.Error("first catalog call created or modified files")
		}

		if err := os.Chmod(overridePath, 0o600); err != nil {
			t.Fatal(err)
		}
		writeConfig(t, overridePath, editedConfig, 0o600)
		if err := os.Chmod(overridePath, 0o400); err != nil {
			t.Fatal(err)
		}
		afterEdit = snapshotTree(t, root)

		if second := callCatalog(t, ctx, session); second != first {
			t.Errorf("live catalog changed after edit: first %s, second %s", first, second)
		}
	})
	if !reflect.DeepEqual(afterEdit, snapshotTree(t, root)) {
		t.Error("serving the catalog created or modified files")
	}

	t.Run("edit visible after restart", func(t *testing.T) {
		ctx, session := startClient(t, command(home, "--config", "./prefs.toml"))
		assertCatalogJSON(t, callCatalog(t, ctx, session), editedCatalog)
	})
	if !reflect.DeepEqual(afterEdit, snapshotTree(t, root)) {
		t.Error("restart created or modified files")
	}

	t.Run("explicit reload", func(t *testing.T) {
		shared := filepath.Join(project, "shared.toml")
		writeConfig(t, shared, projectConfig, 0o600)
		firstCtx, first := startClient(t, command(home, "--config", "./shared.toml"))
		secondCtx, second := startClient(t, command("", "--config", shared))
		independentCtx, independent := startClient(t, command(home))

		assertCatalogJSON(t, callCatalog(t, firstCtx, first), projectCatalog)
		assertCatalogJSON(t, callCatalog(t, secondCtx, second), projectCatalog)
		assertCatalogJSON(t, callCatalog(t, independentCtx, independent), roadmapCatalog)

		writeConfig(t, shared, editedConfig, 0o600)
		assertCatalogJSON(t, callCatalog(t, firstCtx, first), projectCatalog)
		assertCatalogJSON(t, callCatalog(t, secondCtx, second), projectCatalog)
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
				assertCatalogJSON(t, callCatalog(t, firstCtx, first), editedCatalog)
			})
			t.Run("second", func(t *testing.T) {
				t.Parallel()
				assertCatalogJSON(t, callCatalog(t, firstCtx, first), editedCatalog)
			})
			t.Run("other process", func(t *testing.T) {
				t.Parallel()
				assertCatalogJSON(t, callCatalog(t, secondCtx, second), editedCatalog)
			})
		})
		assertCatalogJSON(t, callCatalog(t, independentCtx, independent), roadmapCatalog)

		writeConfig(t, shared, "[updates]\ninterval = '0s'", 0o600)
		assertStartupFailure(t, command(home, "reload", "--config", "shared.toml"), "shared.toml", "updates.interval")
		assertCatalogJSON(t, callCatalog(t, firstCtx, first), editedCatalog)

		writeConfig(t, shared, "[roles.invalid]\npreferences = [{model=42}]", 0o600)
		assertStartupFailure(t, command(home, "reload", "--config", "shared.toml"), "shared.toml", "model")
		assertCatalogJSON(t, callCatalog(t, firstCtx, first), editedCatalog)
		assertCatalogJSON(t, callCatalog(t, secondCtx, second), editedCatalog)

		writeConfig(t, shared, projectConfig, 0o600)
		runReload(t, command("", "reload", "--config", shared))
		writeConfig(t, shared, editedConfig, 0o600)
		assertReloadError(t, firstCtx, first)
		assertReloadError(t, secondCtx, second)
		runReload(t, command(home, "reload", "--config", "shared.toml"))
		assertCatalogJSON(t, callCatalog(t, firstCtx, first), editedCatalog)
		assertCatalogJSON(t, callCatalog(t, secondCtx, second), editedCatalog)

		writeConfig(t, shared, projectConfig, 0o600)
		laterCtx, later := startClient(t, command(home, "--config", "shared.toml"))
		assertCatalogJSON(t, callCatalog(t, laterCtx, later), projectCatalog)
		writeConfig(t, shared, editedConfig, 0o600)
		assertCatalogJSON(t, callCatalog(t, laterCtx, later), projectCatalog)
		runReload(t, command(home, "reload", "--config", "shared.toml"))
		assertCatalogJSON(t, callCatalog(t, laterCtx, later), editedCatalog)

		if err := os.Chmod(defaultPath, 0o600); err != nil {
			t.Fatal(err)
		}
		writeConfig(t, defaultPath, projectConfig, 0o600)
		assertCatalogJSON(t, callCatalog(t, independentCtx, independent), roadmapCatalog)
		runReload(t, command(home, "reload"))
		assertCatalogJSON(t, callCatalog(t, independentCtx, independent), projectCatalog)
		assertCatalogJSON(t, callCatalog(t, firstCtx, first), editedCatalog)
	})

	t.Run("unrelated file at marker path", func(t *testing.T) {
		path := overridePath + reloadSuffix
		writeConfig(t, path, strings.Repeat("x", len(reloadMarker{})), 0o600)
		ctx, session := startClient(t, command(home, "--config", "./prefs.toml"))
		assertCatalogJSON(t, callCatalog(t, ctx, session), editedCatalog)
		assertStartupFailure(t, command(home, "reload", "--config", "./prefs.toml"), "prefs.toml"+reloadSuffix, "is not a Synod reload marker")
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(overridePath, path); err != nil {
			t.Skipf("cannot create symlink: %v", err)
		}
		assertStartupFailure(t, command(home, "reload", "--config", "./prefs.toml"), "prefs.toml"+reloadSuffix, "is not a Synod reload marker")
		assertCatalogJSON(t, callCatalog(t, ctx, session), editedCatalog)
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

func startClient(t *testing.T, cmd *exec.Cmd) (context.Context, *mcp.ClientSession) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	var stderr bytes.Buffer
	if cmd.Stderr == nil {
		cmd.Stderr = &stderr
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "synod-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatalf("connect to Synod: %v", err)
	}
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Errorf("close Synod session: %v", err)
		}
		if stderr.Len() != 0 {
			t.Errorf("unexpected stderr: %q", &stderr)
		}
	})
	return ctx, session
}

func callCatalog(t *testing.T, ctx context.Context, session *mcp.ClientSession) string {
	t.Helper()
	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "synod_roles",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IsError || len(result.Content) != 1 || result.StructuredContent != nil {
		t.Fatalf("want a single text item, got %+v", result)
	}
	item, ok := result.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("want text content, got %T", result.Content[0])
	}
	return item.Text
}

func writeConfig(t *testing.T, path, content string, mode fs.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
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
