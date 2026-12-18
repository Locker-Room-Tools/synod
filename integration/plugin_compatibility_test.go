package integration

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/Locker-Room-Tools/synod/internal/testutil"
	"github.com/Locker-Room-Tools/synod/internal/update"
)

const pluginSource = "plugins/synod"
const previousPluginTag = "v0.0.2"

type installedPluginFixture struct {
	dir    string
	client string
}

func TestPluginCompatibility(t *testing.T) {
	t.Chdir("..")
	minimum := strings.TrimSpace(string(readCompatibilityFile(t, filepath.Join(pluginSource, "minimum-version"))))
	candidate := "v" + nextCompatibilityPatch(t, minimum)
	clients := []string{"codex", "claude"}
	const skill = "skills/delegate/SKILL.md"

	t.Run("previous package with candidate server, staggered refresh and rollback", func(t *testing.T) {
		previous := filepath.Join(archiveCompatibilityRelease(t, previousPluginTag, pluginSource), pluginSource)
		root := t.TempDir()
		home := buildCompatibilityServer(t, ".", root, candidate)
		// PowerShell may initialize its own profile directories under USERPROFILE.
		// Track everything Synod manages, including receipts and rollback copies.
		baseline := map[string]map[string]string{}
		for _, path := range []string{filepath.Join(home, ".local", "bin"), filepath.Join(home, ".config", "synod")} {
			baseline[path] = snapshotTree(t, path)
		}
		packages := make([]installedPluginFixture, len(clients))
		for i, client := range clients {
			packages[i] = installCompatibilityPlugin(t, previous, root, client, "")
		}
		check := func(phase string) {
			t.Helper()
			t.Run(phase, func(t *testing.T) {
				for _, pkg := range packages {
					t.Run(pkg.client, func(t *testing.T) {
						checkCompatibilityLookup(t, pkg, root, home, candidate)
					})
				}
			})
			for dir, before := range baseline {
				after := snapshotTree(t, dir)
				for path, entry := range before {
					if got, ok := after[path]; !ok || got != entry {
						t.Errorf("%s changed or disappeared after %s", filepath.Join(dir, path), phase)
					}
					delete(after, path)
				}
				for path := range after {
					t.Errorf("%s was created after %s", filepath.Join(dir, path), phase)
				}
			}
		}

		check("both clients run the previous package")
		for i, client := range clients {
			packages[i] = installCompatibilityPlugin(t, pluginSource, root, client, "")
			check(client + " refreshes")
		}
		rollback := nextCompatibilityPatch(t, "v"+compatibilityManifestVersion(t, packages[0].dir, "codex"))
		for i, client := range clients {
			packages[i] = installCompatibilityPlugin(t, previous, root, client, rollback)
			if got := compatibilityManifestVersion(t, packages[i].dir, client); got != rollback {
				t.Fatalf("%s rollback package version = %s, want %s", client, got, rollback)
			}
			testutil.AssertFile(t, filepath.Join(packages[i].dir, skill), string(readCompatibilityFile(t, filepath.Join(previous, skill))))
			check(client + " refreshes to the rollback")
		}
	})

	t.Run("current package with released minimum", func(t *testing.T) {
		source := archiveCompatibilityRelease(t, minimum, "*.go", "go.mod", "go.sum")
		// The offline build may need versions absent from the current module's cache.
		download := exec.CommandContext(t.Context(), "go", "mod", "download")
		download.Dir = source
		download.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local")
		if data, err := download.CombinedOutput(); err != nil {
			t.Fatalf("prepare Synod %s dependencies: %v\n%s", minimum, err, data)
		}
		root := t.TempDir()
		home := buildCompatibilityServer(t, source, root, minimum)
		for _, client := range clients {
			t.Run(client, func(t *testing.T) {
				pkg := installCompatibilityPlugin(t, pluginSource, root, client, "")
				checkCompatibilityLookup(t, pkg, root, home, minimum)
			})
		}
	})
}

func archiveCompatibilityRelease(t *testing.T, tag string, paths ...string) string {
	t.Helper()
	ref := "refs/tags/" + tag
	probe := exec.CommandContext(t.Context(), "git", "cat-file", "-e", ref+"^{commit}")
	if err := probe.Run(); err != nil {
		if os.Getenv("SYNOD_REQUIRE_RELEASE_FIXTURES") == "1" {
			t.Fatalf("local release tag %s required: %v", tag, err)
		}
		t.Skipf("local release tag %s unavailable: %v", tag, err)
	}
	output := filepath.Join(t.TempDir(), "release.zip")
	args := append([]string{"archive", "--format=zip", "-o", output, ref, "--"}, paths...)
	if data, err := exec.CommandContext(t.Context(), "git", args...).CombinedOutput(); err != nil {
		t.Fatalf("archive local release %s: %v\n%s", tag, err, data)
	}
	archive, err := zip.OpenReader(output)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	dir := t.TempDir()
	if err := os.CopyFS(dir, archive); err != nil {
		t.Fatal(err)
	}
	return dir
}

func buildCompatibilityServer(t *testing.T, source, root, version string) string {
	t.Helper()
	home := filepath.Join(root, "test home")
	config := filepath.Join(home, ".config", "synod", "synod.toml")
	testutil.WriteFile(t, config, "[roles.'проверка']\npreferences = [{model='unit/one'}]\n", 0o600)
	bin := pluginBinary(home)
	// Older release archives keep the entry point at the module root.
	entry := "./cmd/synod"
	if _, err := os.Stat(filepath.Join(source, "main.go")); err == nil {
		entry = "."
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-buildvcs=false", "-ldflags", "-X main.version="+version, "-o", bin, entry)
	build.Dir = source
	build.Env = append(os.Environ(), "GOPROXY=off", "GOSUMDB=off", "GOTOOLCHAIN=local")
	if data, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build Synod %s: %v\n%s", version, err, data)
	}
	testutil.WriteFile(t, receiptPath(t, bin), "", 0o600)
	return home
}

func installCompatibilityPlugin(t *testing.T, source, root, client, override string) installedPluginFixture {
	t.Helper()
	version := compatibilityManifestVersion(t, source, client)
	if override != "" {
		version = override
	}
	dir := filepath.Join(root, "installed plugins", client, version)
	if err := os.CopyFS(dir, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	if override == "" {
		return installedPluginFixture{dir: dir, client: client}
	}
	for _, manifestClient := range []string{"codex", "claude"} {
		path := compatibilityManifestPath(dir, manifestClient)
		var manifest map[string]json.RawMessage
		readCompatibilityJSON(t, path, &manifest)
		manifest["version"] = json.RawMessage(strconv.Quote(override))
		data, err := json.Marshal(manifest)
		if err != nil {
			t.Fatal(err)
		}
		testutil.WriteFile(t, path, string(data), 0o644)
	}
	return installedPluginFixture{dir: dir, client: client}
}

func compatibilityManifestPath(dir, client string) string {
	return filepath.Join(dir, "."+client+"-plugin", "plugin.json")
}

func compatibilityManifestVersion(t *testing.T, dir, client string) string {
	t.Helper()
	var manifest struct {
		Version string `json:"version"`
	}
	readCompatibilityJSON(t, compatibilityManifestPath(dir, client), &manifest)
	if !update.IsStable("v" + manifest.Version) {
		t.Fatalf("%s fixture has an invalid plugin version %q", client, manifest.Version)
	}
	return manifest.Version
}

func nextCompatibilityPatch(t *testing.T, tag string) string {
	t.Helper()
	if !update.IsStable(tag) {
		t.Fatalf("invalid fixture release tag %q", tag)
	}
	patchStart := strings.LastIndexByte(tag, '.') + 1
	number, err := strconv.Atoi(tag[patchStart:])
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%s%d", tag[1:patchStart], number+1)
}

func checkCompatibilityLookup(t *testing.T, pkg installedPluginFixture, root, home, version string) {
	t.Helper()
	mcpFile := ".mcp.json"
	if pkg.client == "codex" {
		var manifest struct {
			MCPServers string `json:"mcpServers"`
		}
		readCompatibilityJSON(t, compatibilityManifestPath(pkg.dir, pkg.client), &manifest)
		mcpFile = manifest.MCPServers
	}
	var definition struct {
		Servers map[string]struct {
			Command string   `json:"command"`
			Cwd     string   `json:"cwd"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	readCompatibilityJSON(t, filepath.Join(pkg.dir, mcpFile), &definition)
	server := definition.Servers["synod"]
	if server.Command == "" || len(definition.Servers) != 1 {
		t.Fatalf("expected one Synod MCP command in %s", mcpFile)
	}
	command := strings.ReplaceAll(server.Command, "${CLAUDE_PLUGIN_ROOT}", pkg.dir)
	cwd := root
	if server.Cwd != "" {
		cwd = filepath.Join(pkg.dir, server.Cwd)
	}
	path := "/usr/bin:/bin"
	shell, args := "/bin/sh", []string{"-c", "exec \"$@\"", "synod-test", command}
	if runtime.GOOS == "windows" {
		path = filepath.Join(os.Getenv("SystemRoot"), "System32")
		command = filepath.FromSlash(command)
		if !filepath.IsAbs(command) && strings.ContainsRune(command, filepath.Separator) {
			command = filepath.Join(cwd, command)
		}
		shell, args = "cmd.exe", []string{"/d", "/c", "call", command}
	}
	if server.Command == "synod" {
		path = filepath.Join(home, ".local", "bin") + string(os.PathListSeparator) + path
	}
	launch := exec.Command(shell, append(args, server.Args...)...)
	launch.Dir = cwd
	launch.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home, "PATH="+path,
		"TEMP="+root, "TMP="+root, "TMPDIR="+root, "NO_PROXY=", "HTTPS_PROXY=http://127.0.0.1:1")
	ctx, session := testutil.StartClient(t, launch)
	if got := session.InitializeResult().ServerInfo.Version; got != version {
		t.Fatalf("server version = %s, want %s", got, version)
	}
	if !strings.Contains(listCatalogTool(t, ctx, session).Description, "choice_indices") {
		t.Fatal("MCP command did not enable compact mode")
	}
	testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), `{"roles":[{"name":"проверка","preferences":[{"model":"unit/one"}]}]}`)
}

func readCompatibilityJSON(t *testing.T, path string, target any) {
	t.Helper()
	if err := json.Unmarshal(readCompatibilityFile(t, path), target); err != nil {
		t.Fatalf("read fixture JSON %s: %v", path, err)
	}
}

func readCompatibilityFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
