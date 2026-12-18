package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Locker-Room-Tools/synod/internal/testutil"
)

type cycleRelease struct {
	tag, path, digest string
	wait              <-chan struct{}
}

func TestManagedUpdateCycle(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".local", "bin")
	active := filepath.Join(dir, "synod"+executableSuffix())
	config := filepath.Join(home, ".config", "synod", "synod.toml")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}

	var latest atomic.Pointer[cycleRelease]
	var requests, downloads atomic.Int32
	asset := releaseAsset()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		release := latest.Load()
		if release == nil {
			http.NotFound(w, r)
			return
		}
		base := "/download/" + release.tag + "/"
		switch r.URL.Path {
		case "/latest":
			if release.wait != nil {
				select {
				case <-release.wait:
				case <-r.Context().Done():
					return
				}
			}
			fmt.Fprintf(w, "{\"tag_name\":%q,\"assets\":[{\"name\":\"checksums.txt\"},{\"name\":%q}]}", release.tag, asset)
		case base + "checksums.txt":
			fmt.Fprintf(w, "%s  %s\n", release.digest, asset)
		case base + asset:
			downloads.Add(1)
			http.ServeFile(w, r, release.path)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	buildDir := t.TempDir()
	overlay := releaseFixtureOverlay(t, buildDir, server.URL)
	build := func(tag, path string) cycleRelease {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "go", "build", "-overlay", overlay, "-ldflags", "-X main.version="+tag, "-o", path, "../../cmd/synod")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v\n%s", tag, err, output)
		}
		digest, err := fileChecksum(path)
		if err != nil {
			t.Fatal(err)
		}
		return cycleRelease{tag: tag, path: path, digest: digest}
	}
	original := build("v1.9.0", active)
	next := build("v1.10.0", filepath.Join(buildDir, "next"+executableSuffix()))
	last := build("v1.11.0", filepath.Join(buildDir, "last"+executableSuffix()))
	oldReceipt := installReceipt(active, original.digest)
	testutil.WriteFile(t, oldReceipt, "", 0o600)
	command := func(path string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(t.Context(), path, args...)
		cmd.Env = []string{"HOME=" + home, "USERPROFILE=" + home, "HTTP_PROXY=" + server.URL, "HTTPS_PROXY=" + server.URL}
		return cmd
	}
	serveOnce := func(t *testing.T, tag string) context.Context {
		t.Helper()
		ctx, session := testutil.StartClient(t, command(active))
		if got := session.InitializeResult().ServerInfo.Version; got != tag {
			t.Fatalf("MCP server version = %s, want %s", got, tag)
		}
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), testutil.ExpectedCatalog)
		return ctx
	}
	testutil.WriteFile(t, config, testutil.ReadmeConfig, 0o600)
	t.Run("omitted opt-in stays offline", func(t *testing.T) {
		serveOnce(t, original.tag)
	})
	if requests.Load() != 0 {
		t.Fatal("startup without opt-in contacted the release server")
	}
	attempt := filepath.Join(dir, attemptFile)
	if _, err := os.Lstat(attempt); !os.IsNotExist(err) {
		t.Fatalf("startup without opt-in left an attempt marker: %v", err)
	}

	enabled := "[updates]\nenabled = true\n" + testutil.ReadmeConfig
	testutil.WriteFile(t, config, enabled, 0o600)
	ready := make(chan struct{})
	next.wait = ready
	latest.Store(&next)
	t.Run("connected client keeps serving after activation", func(t *testing.T) {
		ctx, session := testutil.StartClient(t, command(active))
		if got := session.InitializeResult().ServerInfo.Version; got != original.tag {
			t.Fatalf("MCP server version = %s, want %s", got, original.tag)
		}
		before := testutil.CallCatalog(t, ctx, session)
		testutil.AssertCatalogJSON(t, before, testutil.ExpectedCatalog)
		close(ready)

		// Activation removes the previous receipt after replacing the executable.
		waitForRemoval(t, ctx, oldReceipt)
		if got := testutil.CallCatalog(t, ctx, session); got != before {
			t.Fatalf("active session catalog changed: %q", got)
		}
		t.Run("next launch uses the new executable", func(t *testing.T) { serveOnce(t, next.tag) })
	})
	testutil.AssertFile(t, config, enabled)
	testutil.AssertFile(t, installReceipt(active, next.digest), "")
	marker, err := os.ReadFile(attempt)
	if err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 3 || downloads.Load() != 1 {
		t.Fatalf("background requests = %d, executable downloads = %d", requests.Load(), downloads.Load())
	}

	disabled := "[updates]\nenabled = false\n" + testutil.ReadmeConfig
	testutil.WriteFile(t, config, disabled, 0o600)
	latest.Store(&last)
	if output, err := command(active, "update").CombinedOutput(); err != nil || !strings.Contains(string(output), "Updated Synod from "+next.tag+" to "+last.tag) {
		t.Fatalf("manual update after a recent background update: %v, %s", err, output)
	}
	testutil.AssertFile(t, attempt, string(marker))
	if requests.Load() != 6 || downloads.Load() != 2 {
		t.Fatalf("requests after manual update = %d, executable downloads = %d", requests.Load(), downloads.Load())
	}
	if err := os.Remove(attempt); err != nil {
		t.Fatal(err)
	}
	backup := func(release cycleRelease) string {
		return filepath.Join(dir, backupDirectory, "synod-"+release.tag+"-"+release.digest+executableSuffix())
	}
	t.Run("opt-out still prunes older verified rollbacks", func(t *testing.T) {
		ctx := serveOnce(t, last.tag)
		waitForRemoval(t, ctx, backup(original))
		waitForRemoval(t, ctx, backup(original)+backupMarkerSuffix)
	})
	if requests.Load() != 6 {
		t.Fatal("opted-out startup contacted the release server")
	}
	if _, err := os.Lstat(attempt); !os.IsNotExist(err) {
		t.Fatalf("opted-out startup left an attempt marker: %v", err)
	}
	rollback := backup(next)
	testutil.AssertFile(t, rollback+backupMarkerSuffix, backupMarkerContents(rollback))
	if output, err := command(rollback, "version").CombinedOutput(); err != nil || strings.TrimSpace(string(output)) != next.tag {
		t.Fatalf("retained rollback version: %v, %s", err, output)
	}

	corrupt := cycleRelease{tag: "v1.12.0", path: next.path, digest: last.digest}
	latest.Store(&corrupt)
	if output, err := command(active, "update").CombinedOutput(); err == nil || !strings.Contains(string(output), "checksum mismatch") {
		t.Fatalf("corrupt update: %v, %s", err, output)
	}
	latest.Store(&next)
	if output, err := command(active, "update").CombinedOutput(); err != nil || !strings.Contains(string(output), "No newer release than "+last.tag) {
		t.Fatalf("older release: %v, %s", err, output)
	}
	if requests.Load() != 10 || downloads.Load() != 3 {
		t.Fatalf("requests after rejected releases = %d, executable downloads = %d", requests.Load(), downloads.Load())
	}
	t.Run("rejected releases leave the installation usable", func(t *testing.T) { serveOnce(t, last.tag) })
	testutil.AssertFile(t, installReceipt(active, last.digest), "")
	testutil.AssertFile(t, config, disabled)
}

func waitForRemoval(t *testing.T, ctx context.Context, path string) {
	t.Helper()
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		select {
		case <-tick.C:
		case <-ctx.Done():
			t.Fatalf("timed out waiting for removal of %q: %v", path, ctx.Err())
		}
	}
}

// Redirect only the release origins so the fixture uses the real CLI and activation code.
func releaseFixtureOverlay(t *testing.T, dir, origin string) string {
	t.Helper()
	path, err := filepath.Abs("release.go")
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(source), releaseMetadataURL) != 1 || strings.Count(string(source), releaseDownloadURL) != 1 {
		t.Fatal("expected one occurrence of each release origin")
	}
	replacement := filepath.Join(dir, "release.go")
	text := strings.NewReplacer(releaseMetadataURL, origin+"/latest", releaseDownloadURL, origin+"/download").Replace(string(source))
	testutil.WriteFile(t, replacement, text, 0o600)
	overlay := filepath.Join(dir, "overlay.json")
	data, err := json.Marshal(map[string]map[string]string{"Replace": {path: replacement}})
	if err != nil {
		t.Fatal(err)
	}
	testutil.WriteFile(t, overlay, string(data), 0o600)
	return overlay
}
