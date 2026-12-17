package update

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const attemptFile = ".synod-update-attempt"
const attemptFormat = "synod-check-v1 " + time.RFC3339Nano + "\n"

// AtStartup prunes old backups and checks for updates when enabled.
func AtStartup(ctx context.Context, version string, interval time.Duration) {
	suffix := executableSuffix()
	active, original, err := managedExecutable(suffix)
	if err != nil {
		return
	}
	// Keep GC offline and finish it before competing for the same lock.
	_, _ = cleanupInstallation(active, original, suffix, version)
	if interval == 0 || ctx.Err() != nil {
		return
	}
	if !claimUpdate(active, original, time.Now, interval) {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	asset := releaseAsset()
	_, err = updateInstallation(ctx, active, original, version, asset, suffix, githubReleases(version))
	if err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintf(os.Stderr, "synod: background update failed: %v (retry with synod update)\n", err)
	}
}

// Record attempts, including failed ones, so simultaneous clients and offline
// restarts do not each contact GitHub. Never hold the lock during a download.
func claimUpdate(active string, original os.FileInfo, clock func() time.Time, interval time.Duration) bool {
	dir := filepath.Dir(active)
	unlock, err := lockInstallation(dir)
	if err != nil {
		return false
	}
	defer unlock()
	if checkExecutable(active, original) != nil {
		return false
	}
	now := clock()
	path := filepath.Join(dir, attemptFile)
	info, err := os.Lstat(path)
	if err == nil {
		if !info.Mode().IsRegular() || info.Size() > 80 {
			return false
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return false
		}
		last, err := time.Parse(attemptFormat, string(data))
		if err != nil || (!last.After(now) && now.Sub(last) < interval) {
			return false
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return false
	}

	staged, err := os.CreateTemp(dir, ".synod-attempt-*")
	if err != nil {
		return false
	}
	defer os.Remove(staged.Name())
	_, writeErr := staged.WriteString(now.UTC().Format(attemptFormat))
	closeErr := staged.Close()
	return writeErr == nil && closeErr == nil && os.Rename(staged.Name(), path) == nil
}
