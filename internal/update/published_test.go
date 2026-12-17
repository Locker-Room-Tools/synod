package update

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/Locker-Room-Tools/synod/internal/testutil"
)

// Only manual CI runs opt into downloading and executing published releases.
func TestPublishedUpgrade(t *testing.T) {
	from := os.Getenv("SYNOD_TEST_UPGRADE_FROM")
	if from == "" {
		t.Skip("set SYNOD_TEST_UPGRADE_FROM to an older public release")
	}
	if !IsStable(from) {
		t.Fatal("expected a stable vMAJOR.MINOR.PATCH tag")
	}
	home := filepath.Join(t.TempDir(), "isolated home")
	config := filepath.Join(home, ".config", "synod", "synod.toml")
	testutil.WriteFile(t, config, testutil.ReadmeConfig, 0o600)
	bin := filepath.Join(home, ".local", "bin", "synod"+executableSuffix())
	env := append(os.Environ(), "HOME="+home, "USERPROFILE="+home)
	command := func(program string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(t.Context(), program, args...)
		cmd.Env = env
		return cmd
	}
	run := func(cmd *exec.Cmd) string {
		t.Helper()
		output, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", cmd, err, output)
		}
		testutil.AssertFile(t, config, testutil.ReadmeConfig)
		t.Log(strings.TrimSpace(string(output)))
		return strings.TrimSpace(string(output))
	}

	// Pin only the bootstrap URL in a temporary copy. The updater uses real GitHub metadata.
	script := "install.sh"
	if runtime.GOOS == "windows" {
		script = "install.ps1"
	}
	source, err := os.ReadFile(filepath.Join("..", "..", "plugins", "synod", script))
	if err != nil {
		t.Fatal(err)
	}
	const latest = "/releases/latest/download"
	if strings.Count(string(source), latest) != 1 {
		t.Fatal("installer must contain one latest release URL")
	}
	path := filepath.Join(home, script)
	testutil.WriteFile(t, path, strings.Replace(string(source), latest, "/releases/download/"+from, 1), 0o600)
	if runtime.GOOS == "windows" {
		run(command("pwsh", "-NoProfile", "-File", path))
	} else {
		run(command("sh", path))
	}
	if got := run(command(bin, "version")); got != from {
		t.Fatalf("installed %s, expected %s", got, from)
	}
	digest, err := fileChecksum(bin)
	if err != nil {
		t.Fatal(err)
	}
	run(command(bin, "update"))
	to := run(command(bin, "version"))
	if !IsStable(to) || !newerVersion(to, from) {
		t.Fatalf("expected upgrade from %s, got %s", from, to)
	}
	backup := filepath.Join(filepath.Dir(bin), backupDirectory, fmt.Sprintf("synod-%s-%s%s", from, digest, executableSuffix()))
	if got, err := fileChecksum(backup); err != nil || got != digest {
		t.Fatalf("invalid rollback copy: %s, %v", got, err)
	}
	run(command(bin, "cleanup"))
	for _, name := range []string{backup, backup + backupMarkerSuffix} {
		if _, err := os.Lstat(name); !os.IsNotExist(err) {
			t.Fatalf("expected cleanup of %s, got %v", name, err)
		}
	}
	// testutil.StartClient closes the session during cleanup, after t.Context is canceled.
	cmd := exec.Command(bin)
	cmd.Env = append(env, "HTTPS_PROXY=http://127.0.0.1:1", "HTTP_PROXY=http://127.0.0.1:1", "NO_PROXY=", "no_proxy=")
	ctx, session := testutil.StartClient(t, cmd)
	if got := session.InitializeResult().ServerInfo.Version; got != to {
		t.Fatalf("MCP server version %q, want %q", got, to)
	}
	testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), testutil.ExpectedCatalog)
	testutil.AssertFile(t, config, testutil.ReadmeConfig)
	t.Log("verified catalog with GitHub unavailable")
}
