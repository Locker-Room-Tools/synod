package update

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Locker-Room-Tools/synod/internal/testutil"
)

func TestUpdateClaim(t *testing.T) {
	dir := t.TempDir()
	active := filepath.Join(dir, "synod")
	testutil.WriteFile(t, active, oldExecutable, 0o755)
	info := fileInfo(t, active)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	claim := func() bool {
		return claimUpdate(active, info, func() time.Time { return now }, time.Hour)
	}
	var count atomic.Int32
	var group sync.WaitGroup
	for range 10 {
		group.Go(func() {
			if claim() {
				count.Add(1)
			}
		})
	}
	group.Wait()
	if count.Load() != 1 {
		t.Fatalf("got %d competing update claims", count.Load())
	}
	now = now.Add(time.Hour - time.Second)
	if claim() {
		t.Fatal("retried a failed or interrupted attempt too soon")
	}
	now = now.Add(time.Second)
	if !claim() {
		t.Fatal("attempt did not expire at the interval boundary")
	}
	now = now.Add(-time.Hour)
	if !claim() || claim() {
		t.Fatal("clock rollback should recover with one claim")
	}

	path := filepath.Join(dir, attemptFile)
	testutil.WriteFile(t, path, "foreign data", 0o600)
	if claim() {
		t.Fatal("replaced an unknown state file")
	}
	testutil.AssertFile(t, path, "foreign data")
}

func TestCanceledUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "synod")
	testutil.WriteFile(t, path, oldExecutable, 0o755)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	source := localRelease(t, "v1.10.0", "")
	transport := source.client.Transport
	source.client.Transport = fixtureTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == "/latest" {
			cancel()
		}
		return transport.RoundTrip(req)
	})
	if _, err := updateInstallation(ctx, path, fileInfo(t, path), "v1.9.0", fixtureAsset, "", source); err == nil {
		t.Fatal("canceled update unexpectedly succeeded")
	}
	testutil.AssertFile(t, path, oldExecutable)
}

func TestChangedInstallationDuringDownload(t *testing.T) {
	dir := t.TempDir()
	active := filepath.Join(dir, "synod"+executableSuffix())
	testutil.WriteFile(t, active, oldExecutable, 0o755)
	original := fileInfo(t, active)
	source := localRelease(t, "v1.10.0", "")
	transport := source.client.Transport
	source.client.Transport = fixtureTransport(func(req *http.Request) (*http.Response, error) {
		if strings.HasSuffix(req.URL.Path, "/"+fixtureAsset) {
			if err := os.Rename(active, active+".old"); err != nil {
				t.Fatal(err)
			}
			testutil.WriteFile(t, active, "newer local installation", 0o755)
		}
		return transport.RoundTrip(req)
	})
	_, err := updateInstallation(t.Context(), active, original, "v1.9.0", fixtureAsset, executableSuffix(), source)
	if err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("expected replacement rejection, got %v", err)
	}
	testutil.AssertFile(t, active, "newer local installation")
}

// Use real tagged processes and an isolated proxy so no request can reach GitHub.
func testManagedStartup(t *testing.T, home, binary string) {
	config := filepath.Join(home, ".config", "synod", "synod.toml")
	enabled := "[updates]\nenabled = true\n" + testutil.ReadmeConfig
	testutil.WriteFile(t, config, enabled, 0o600)
	var requests atomic.Int32
	started := make(chan struct{})
	unblock := make(chan struct{})
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		if n == 1 {
			close(started)
			<-unblock
		}
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	defer proxy.Close()
	defer close(unblock)
	command := func(args ...string) *exec.Cmd {
		cmd := exec.Command(binary, args...)
		cmd.Env = []string{"HOME=" + home, "USERPROFILE=" + home, "HTTPS_PROXY=" + proxy.URL}
		return cmd
	}
	t.Run("override cannot enable updates", func(t *testing.T) {
		ctx, s := testutil.StartClient(t, command("--config", config))
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, s), testutil.ExpectedCatalog)
	})
	if requests.Load() != 0 {
		t.Fatal("override contacted GitHub")
	}
	t.Run("one check while two clients serve roles", func(t *testing.T) {
		ctx, first := testutil.StartClient(t, command())
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("no background check")
		}
		ctx2, second := testutil.StartClient(t, command())
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, first), testutil.ExpectedCatalog)
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx2, second), testutil.ExpectedCatalog)
		// Manual updates bypass the attempt marker and do not wait for the background download.
		if output, err := command("update").CombinedOutput(); err == nil || !bytes.Contains(output, []byte("Forbidden")) {
			t.Fatalf("manual update: %v, %s", err, output)
		}
	})
	if requests.Load() != 2 {
		t.Fatalf("expected one background and one explicit request, got %d", requests.Load())
	}
	// A failed check must also leave roles available for the full interval.
	t.Run("retry after failure", func(t *testing.T) {
		path := filepath.Join(home, ".local", "bin", attemptFile)
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		cmd := command()
		reader, writer := io.Pipe()
		t.Cleanup(func() { writer.Close(); reader.Close() })
		cmd.Stderr = writer
		diagnostic := make(chan string, 1)
		go func() {
			line, _ := bufio.NewReader(reader).ReadString('\n')
			diagnostic <- line
			io.Copy(io.Discard, reader)
		}()
		ctx, s := testutil.StartClient(t, cmd)
		select {
		case msg := <-diagnostic:
			if !strings.Contains(msg, "background update failed") || !strings.Contains(msg, "Forbidden") {
				t.Fatalf("diagnostic: %q", msg)
			}
		case <-ctx.Done():
			t.Fatal("no retry observed")
		}
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, s), testutil.ExpectedCatalog)
	})
	t.Run("offline restart", func(t *testing.T) {
		ctx, s := testutil.StartClient(t, command())
		testutil.AssertCatalogJSON(t, testutil.CallCatalog(t, ctx, s), testutil.ExpectedCatalog)
	})
	if requests.Load() != 3 {
		t.Fatalf("unexpected request count %d", requests.Load())
	}
	testutil.AssertFile(t, config, enabled)
	if got, err := os.ReadFile(filepath.Join(home, ".local", "bin", attemptFile)); err != nil || len(got) == 0 {
		t.Fatalf("missing attempt marker: %v", err)
	}
}
