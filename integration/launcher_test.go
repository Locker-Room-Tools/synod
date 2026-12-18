package integration

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Locker-Room-Tools/synod/internal/testutil"
)

func TestPluginLauncher(t *testing.T) {
	t.Chdir("..")
	root := t.TempDir()
	home := filepath.Join(root, "test home")
	plugin := filepath.Join(root, "installed plugin")
	config := filepath.Join(home, ".config", "synod", "synod.toml")
	const prefs = "[roles.'проверка']\npreferences = [{model='unit/one'}]\n"
	testutil.WriteFile(t, config, prefs, 0o600)
	for _, name := range []string{"launch", "launch.cmd", "install.sh", "install.ps1", "minimum-version"} {
		data, err := os.ReadFile(filepath.Join("plugins", "synod", name))
		if err != nil {
			t.Fatal(err)
		}
		testutil.WriteFile(t, filepath.Join(plugin, name), string(data), 0o755)
	}
	bin := pluginBinary(home)
	build := exec.CommandContext(t.Context(), "go", "build", "-ldflags", "-X main.version=v0.10.0", "-o", bin, "./cmd/synod")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v, %s", err, out)
	}
	receipt := receiptPath(t, bin)
	command := func() *exec.Cmd {
		cmd := exec.Command(filepath.Join(plugin, "launch"))
		if runtime.GOOS == "windows" {
			cmd = exec.Command("cmd.exe", "/d", "/c", "call", filepath.Join(plugin, "launch"))
		}
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "HOME="+home, "USERPROFILE="+home, "HTTPS_PROXY=http://127.0.0.1:1")
		if runtime.GOOS == "windows" {
			cmd.Env = append(cmd.Env, "PATH="+filepath.Join(os.Getenv("SystemRoot"), "System32"))
		}
		return cmd
	}
	refuse := func(reason string) {
		t.Helper()
		cmd := command()
		var stdout, stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err == nil || stdout.Len() != 0 || !strings.Contains(stderr.String(), reason) {
			t.Fatalf("want failure mentioning %q, got %v, stdout=%q stderr=%q", reason, err, stdout.String(), stderr.String())
		}
	}
	refuse("Unverified")
	testutil.WriteFile(t, receipt, "unrelated", 0o600)
	refuse("Unverified")
	testutil.AssertFile(t, receipt, "unrelated")
	testutil.WriteFile(t, receipt, "", 0o600)
	minimum := filepath.Join(plugin, "minimum-version")
	testutil.WriteFile(t, minimum, "v1.0.0\n", 0o600)
	refuse("update")
	testutil.WriteFile(t, minimum, "v0.9.9\n", 0o600)
	t.Run("offline compact MCP from a different directory", func(t *testing.T) {
		ctx, s := testutil.StartClient(t, command())
		if s.InitializeResult().ServerInfo.Version != "v0.10.0" {
			t.Fatal("wrong executable")
		}
		if !strings.Contains(listCatalogTool(t, ctx, s).Description, "choice_indices") {
			t.Fatal("missing compact mode")
		}
		if data := testutil.CallCatalog(t, ctx, s); !strings.Contains(data, "проверка") || !strings.Contains(data, "unit/one") {
			t.Fatalf("unexpected roles: %s", data)
		}
	})
	testutil.AssertFile(t, config, prefs)
	if err := os.Remove(config); err != nil {
		t.Fatal(err)
	}
	refuse("synod.toml")
}

func pluginBinary(home string) string {
	name := "synod"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(home, ".local", "bin", name)
}

func receiptPath(t *testing.T, bin string) string {
	t.Helper()
	data, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(filepath.Dir(bin), fmt.Sprintf(".synod-installed-%x", sha256.Sum256(data)))
}
