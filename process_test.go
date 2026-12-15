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

	root := t.TempDir()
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
		if !strings.Contains(stderr.String(), path) || !strings.Contains(stderr.String(), detail) {
			t.Errorf("stderr = %q, want path %q and detail %q", &stderr, path, detail)
		}
		if strings.Contains(stderr.String(), "private comment") {
			t.Errorf("stderr exposed configuration contents: %q", &stderr)
		}
		if !reflect.DeepEqual(before, snapshotTree(t, root)) {
			t.Error("startup failure created or modified files")
		}
	}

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
		if fields["type"] != "object" || fields["additionalProperties"] != false || tool.OutputSchema != nil {
			t.Fatalf("unexpected tool schemas: input %s, output %v", schema, tool.OutputSchema)
		}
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

	t.Run("absolute override without home", func(t *testing.T) {
		ctx, session := startClient(t, command("", "--config", filepath.Join(project, "synod.toml")))
		assertCatalogJSON(t, callCatalog(t, ctx, session), projectCatalog)
	})

	writeConfig(t, overridePath, projectConfig, 0o400)
	var afterEdit map[string]string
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
}

func startClient(t *testing.T, cmd *exec.Cmd) (context.Context, *mcp.ClientSession) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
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
