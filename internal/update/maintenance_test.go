package update

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/Locker-Room-Tools/synod/internal/testutil"
)

const oldExecutable = "installed Synod release"
const newExecutable = "verified Synod release"
const fixtureAsset = "synod-darwin-arm64"

func TestUpdateReleaseFixture(t *testing.T) {
	for _, tt := range []struct {
		name, tag, change, errorPart string
	}{
		{name: "newer", tag: "v1.10.0"},
		{name: "current", tag: "v1.9.0"},
		{name: "older", tag: "v1.8.99"},
		{name: "no prerelease", tag: "v2.0.0-rc.1", errorPart: "stable version"},
		{name: "missing asset", tag: "v1.10.0", change: "asset", errorPart: "exactly one synod"},
		{name: "missing checksum file", tag: "v1.10.0", change: "missing-file", errorPart: "HTTP 404"},
		{name: "missing checksum entry", tag: "v1.10.0", change: "missing-entry", errorPart: "missing checksum"},
		{name: "duplicate checksum", tag: "v1.10.0", change: "duplicate", errorPart: "duplicate checksum"},
		{name: "invalid checksum", tag: "v1.10.0", change: "invalid", errorPart: "invalid or duplicate checksum"},
		{name: "corrupt download", tag: "v1.10.0", change: "corrupt", errorPart: "checksum mismatch"},
		{name: "interrupted download", tag: "v1.10.0", change: "interrupt", errorPart: "unexpected EOF"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			suffix := executableSuffix()
			active := filepath.Join(dir, "synod"+suffix)
			config := filepath.Join(dir, "synod.toml")
			testutil.WriteFile(t, active, oldExecutable, 0o755)
			testutil.WriteFile(t, config, testutil.ReadmeConfig, 0o600)
			source := localRelease(t, tt.tag, tt.change)
			oldReceipt := installReceipt(active, fmt.Sprintf("%x", sha256.Sum256([]byte(oldExecutable))))
			if tt.name == "newer" {
				testutil.WriteFile(t, oldReceipt, "", 0o600)
			}

			next, err := updateInstallation(t.Context(), active, fileInfo(t, active), "v1.9.0", fixtureAsset, suffix, source)
			if tt.errorPart != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errorPart) {
					t.Fatalf("update error = %v, want %q", err, tt.errorPart)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			testutil.AssertFile(t, config, testutil.ReadmeConfig)
			if tt.name == "newer" {
				if next != tt.tag {
					t.Errorf("installed version = %q, want %s", next, tt.tag)
				}
				testutil.AssertFile(t, active, newExecutable)
				if _, err := os.Lstat(oldReceipt); !os.IsNotExist(err) {
					t.Fatal("obsolete receipt survived activation")
				}
				testutil.AssertFile(t, installReceipt(active, testRelease("").digest), "")
				digest := sha256.Sum256([]byte(oldExecutable))
				testutil.AssertFile(t, filepath.Join(dir, backupDirectory, fmt.Sprintf("synod-v1.9.0-%x%s", digest, suffix)), oldExecutable)
			} else {
				if tt.errorPart == "" && next != "v1.9.0" {
					t.Errorf("installed version = %q, want v1.9.0", next)
				}
				testutil.AssertFile(t, active, oldExecutable)
				entries, err := os.ReadDir(dir)
				if err != nil || len(entries) != 2 {
					t.Errorf("unexpected files after update: %v, %v", entries, err)
				}
			}
		})
	}
}

func localRelease(t *testing.T, tag, change string) releaseSource {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
		asset := fixtureAsset
		if change == "asset" {
			asset = "other-platform"
		}
		fmt.Fprintf(w, `{"tag_name":%q,"assets":[{"name":"checksums.txt"},{"name":%q}]}`, tag, asset)
	})
	base := "/download/" + tag + "/"
	mux.HandleFunc(base+"checksums.txt", func(w http.ResponseWriter, r *http.Request) {
		line := fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(newExecutable)), fixtureAsset)
		switch change {
		case "missing-file":
			http.NotFound(w, r)
			return
		case "missing-entry":
			line = strings.Replace(line, fixtureAsset, fixtureAsset+".old", 1)
		case "duplicate":
			line += line
		case "invalid":
			line = strings.ToUpper(line[:64]) + line[64:]
		}
		fmt.Fprint(w, line)
	})
	mux.HandleFunc(base+fixtureAsset, func(w http.ResponseWriter, _ *http.Request) {
		switch change {
		case "interrupt":
			w.Header().Set("Content-Length", "200")
			fmt.Fprint(w, newExecutable[:5])
		case "corrupt":
			fmt.Fprint(w, "bad download")
		default:
			fmt.Fprint(w, newExecutable)
		}
	})
	client := &http.Client{Transport: fixtureTransport(func(request *http.Request) (*http.Response, error) {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, request)
		response := recorder.Result()
		if change == "interrupt" && request.URL.Path == base+fixtureAsset {
			response.Body = io.NopCloser(io.MultiReader(response.Body, iotest.ErrReader(io.ErrUnexpectedEOF)))
		}
		return response, nil
	})}
	return releaseSource{client: client, metadata: "https://fixture.invalid/latest", download: "https://fixture.invalid/download"}
}

type fixtureTransport func(*http.Request) (*http.Response, error)

func (transport fixtureTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func testRelease(path string) stagedRelease {
	return stagedRelease{path: path, digest: fmt.Sprintf("%x", sha256.Sum256([]byte(newExecutable)))}
}

func TestActivationFailureKeepsExecutable(t *testing.T) {
	for _, mode := range []struct {
		name    string
		windows bool
	}{
		{"replace", false},
		{"move and restore", true},
	} {
		t.Run(mode.name, func(t *testing.T) {
			dir := t.TempDir()
			active := filepath.Join(dir, "synod")
			testutil.WriteFile(t, active, oldExecutable, 0o755)
			err := activateUpdate(active, testRelease(filepath.Join(dir, "missing")), "v1.9.0", "", mode.windows)
			if err == nil || !strings.Contains(err.Error(), "activate update") {
				t.Fatalf("expected activation error, got %v", err)
			}
			testutil.AssertFile(t, active, oldExecutable)
			if _, err := os.Lstat(installReceipt(active, testRelease("").digest)); !os.IsNotExist(err) {
				t.Fatal("failed activation left a receipt")
			}
			backups, err := os.ReadDir(filepath.Join(dir, backupDirectory))
			if err != nil || len(backups) != 0 {
				t.Errorf("unexpected backup entries after restoring active executable: %v, %v", backups, err)
			}
		})
	}
}

func TestCleanupOnlyManagedInactiveVersions(t *testing.T) {
	dir := t.TempDir()
	active := filepath.Join(dir, "synod")
	staged := filepath.Join(dir, "staged")
	testutil.WriteFile(t, active, oldExecutable, 0o755)
	testutil.WriteFile(t, staged, newExecutable, 0o755)
	if err := activateUpdate(active, testRelease(staged), "v1.9.0", "", false); err != nil {
		t.Fatal(err)
	}
	backups := filepath.Join(dir, backupDirectory)
	unrelated := filepath.Join(backups, "notes.txt")
	testutil.WriteFile(t, unrelated, "notes", 0o600)
	digest := sha256.Sum256([]byte(newExecutable))
	impostor := filepath.Join(backups, fmt.Sprintf("synod-v8.7.6-%x", digest))
	testutil.WriteFile(t, impostor, "unrelated file", 0o600)
	unmanaged := filepath.Join(backups, fmt.Sprintf("synod-v5.4.3-%x", digest))
	testutil.WriteFile(t, unmanaged, newExecutable, 0o600)
	nested := filepath.Join(backups, "nested", "keep.txt")
	testutil.WriteFile(t, nested, "nested", 0o600)
	link := filepath.Join(backups, fmt.Sprintf("synod-v3.2.1-%x", digest))
	linkErr := os.Symlink(active, link)
	hardlink := filepath.Join(backups, fmt.Sprintf("synod-v3.2.0-%x", digest))
	hardlinkErr := os.Link(active, hardlink)

	for _, want := range []int{1, 0} {
		removed, err := cleanupInstallation(active, fileInfo(t, active), "", "")
		if err != nil || removed != want {
			t.Fatalf("cleanup removed %d, want %d, error %v", removed, want, err)
		}
	}
	testutil.AssertFile(t, active, newExecutable)
	testutil.AssertFile(t, unrelated, "notes")
	testutil.AssertFile(t, impostor, "unrelated file")
	testutil.AssertFile(t, unmanaged, newExecutable)
	testutil.AssertFile(t, nested, "nested")
	if linkErr == nil {
		if target, err := os.Readlink(link); err != nil || target != active {
			t.Errorf("symlink changed: %q, %v", target, err)
		}
	}
	if hardlinkErr == nil {
		if !os.SameFile(fileInfo(t, hardlink), fileInfo(t, active)) {
			t.Error("active executable hardlink changed")
		}
	}
}

func TestTaggedVersionUsesManagedPath(t *testing.T) {
	home := t.TempDir()
	binary := filepath.Join(home, "synod"+executableSuffix())
	build := exec.CommandContext(t.Context(), "go", "build", "-ldflags", "-X main.version=v1.9.0", "-o", binary, "../../cmd/synod")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build tagged Synod: %v\n%s", err, output)
	}

	command := func(path string, args ...string) *exec.Cmd {
		cmd := exec.Command(path, args...)
		cmd.Env = []string{"HOME=" + home, "USERPROFILE=" + home}
		return cmd
	}
	if output, err := command(binary, "version").CombinedOutput(); err != nil || strings.TrimSpace(string(output)) != "v1.9.0" {
		t.Fatalf("tagged version exit = %v, output = %q", err, output)
	}
	if output, err := command(binary, "update").CombinedOutput(); err == nil || !strings.Contains(string(output), "requires the managed installation") {
		t.Fatalf("unmanaged update exit = %v, output = %q", err, output)
	}

	managed := filepath.Join(home, ".local", "bin", filepath.Base(binary))
	if err := os.MkdirAll(filepath.Dir(managed), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(binary, managed); err != nil {
		t.Fatal(err)
	}
	if output, err := command(managed, "cleanup").CombinedOutput(); err != nil || !strings.Contains(string(output), "Removed 0") {
		t.Fatalf("managed cleanup exit = %v, output = %q", err, output)
	}
	config := filepath.Join(home, "prefs.toml")
	testutil.WriteFile(t, config, testutil.ReadmeConfig, 0o600)
	dir := filepath.Dir(managed)
	backup := func(tag string) string {
		t.Helper()
		name := fmt.Sprintf("synod-%s-%x%s", tag, sha256.Sum256([]byte(tag)), executableSuffix())
		path := filepath.Join(dir, backupDirectory, name)
		testutil.WriteFile(t, path, tag, 0o600)
		if err := createBackupMarker(path); err != nil {
			t.Fatal(err)
		}
		return path
	}
	old := backup("v1.8.9")
	previous := backup("v1.8.10")
	corrupt := backup("v1.8.11")
	testutil.WriteFile(t, corrupt, "changed", 0o600)
	future := backup("v1.10.0")

	serveOnce := func(t *testing.T) {
		ctx, session := testutil.StartClient(t, command(managed, "--config", config))
		info := session.InitializeResult()
		if info == nil || info.ServerInfo == nil || info.ServerInfo.Version != "v1.9.0" {
			t.Fatalf("unexpected MCP initialization: %+v", info)
		}
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, session), testutil.ExpectedCatalog)
	}
	unlock, err := lockInstallation(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("busy installation still serves roles", serveOnce)
	unlock()
	testutil.AssertFile(t, old, "v1.8.9")
	t.Run("next startup prunes older verified versions", serveOnce)
	for _, path := range []string{old, old + backupMarkerSuffix} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Errorf("expected %q to be removed, got %v", path, err)
		}
	}
	testutil.AssertFile(t, previous, "v1.8.10")
	testutil.AssertFile(t, previous+backupMarkerSuffix, backupMarkerContents(previous))
	testutil.AssertFile(t, corrupt, "changed")
	testutil.AssertFile(t, future, "v1.10.0")
	testutil.AssertFile(t, config, testutil.ReadmeConfig)
	t.Run("background updates", func(t *testing.T) { testManagedStartup(t, home, managed) })
}

func fileInfo(t *testing.T, path string) os.FileInfo {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func TestExistingBackupMarkerPreservesActiveFile(t *testing.T) {
	dir := t.TempDir()
	active := filepath.Join(dir, "synod")
	staged := filepath.Join(dir, "staged")
	testutil.WriteFile(t, active, oldExecutable, 0o755)
	testutil.WriteFile(t, staged, newExecutable, 0o755)
	digest := sha256.Sum256([]byte(oldExecutable))
	marker := filepath.Join(dir, backupDirectory, fmt.Sprintf("synod-v1.9.0-%x%s", digest, backupMarkerSuffix))
	testutil.WriteFile(t, marker, "user file", 0o600)
	if err := activateUpdate(active, testRelease(staged), "v1.9.0", "", true); err == nil {
		t.Fatal("expected a backup marker collision")
	}
	testutil.AssertFile(t, active, oldExecutable)
	testutil.AssertFile(t, marker, "user file")
	testutil.AssertFile(t, staged, newExecutable)
}
