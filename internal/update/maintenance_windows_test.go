package update

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/Locker-Room-Tools/synod/internal/testutil"
)

func TestLockedExecutableCanBeUpdatedAfterRelease(t *testing.T) {
	dir := t.TempDir()
	active := filepath.Join(dir, "synod.exe")
	testutil.WriteFile(t, active, oldExecutable, 0o755)
	digest, err := fileChecksum(active)
	if err != nil {
		t.Fatal(err)
	}
	receipt := installReceipt(active, digest)
	testutil.WriteFile(t, receipt, "", 0o600)
	source := localRelease(t, "v1.10.0", "")
	update := func(t *testing.T) (string, error) {
		t.Helper()
		return updateInstallation(t.Context(), active, fileInfo(t, active), "v1.9.0", fixtureAsset, ".exe", source)
	}
	backupDir := filepath.Join(dir, backupDirectory)

	t.Run("replacement denied while a handle excludes delete sharing", func(t *testing.T) {
		name, err := syscall.UTF16PtrFromString(active)
		if err != nil {
			t.Fatal(err)
		}
		handle, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer syscall.CloseHandle(handle)

		if _, err := update(t); err == nil || !strings.Contains(err.Error(), "save previous executable (close running Synod clients and retry if locked)") {
			t.Fatalf("expected a locked executable failure with retry guidance, got %v", err)
		}
		testutil.AssertFile(t, active, oldExecutable)
		testutil.AssertFile(t, receipt, "")
		if entries, err := os.ReadDir(backupDir); err != nil || len(entries) != 0 {
			t.Fatalf("failed activation reserved backup entries: %v, %v", entries, err)
		}
		if _, err := os.Lstat(installReceipt(active, testRelease("").digest)); !os.IsNotExist(err) {
			t.Fatalf("failed activation reserved a new receipt: %v", err)
		}
	})
	if tag, err := update(t); err != nil || tag != "v1.10.0" {
		t.Fatalf("update after releasing the handle = %q, %v", tag, err)
	}
	testutil.AssertFile(t, active, newExecutable)
	testutil.AssertFile(t, installReceipt(active, testRelease("").digest), "")
	backup := filepath.Join(backupDir, fmt.Sprintf("synod-v1.9.0-%s.exe", digest))
	testutil.AssertFile(t, backup, oldExecutable)
	testutil.AssertFile(t, backup+backupMarkerSuffix, backupMarkerContents(backup))
}
