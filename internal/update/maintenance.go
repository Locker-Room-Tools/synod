package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Cleanup removes verified inactive backups, including the rollback copy.
func Cleanup() (int, error) {
	suffix := executableSuffix()
	active, original, err := managedExecutable(suffix)
	if err != nil {
		return 0, err
	}
	return cleanupInstallation(active, original, suffix, "")
}

// InstallLatest updates a managed installation and returns the resulting version.
func InstallLatest(version string) (string, error) {
	if !IsStable(version) {
		return "", fmt.Errorf("self-update requires an installed stable release (current version %s)", version)
	}
	suffix := executableSuffix()
	active, original, err := managedExecutable(suffix)
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "darwin", "linux", "windows":
	default:
		return "", fmt.Errorf("no release asset for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	if runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64" {
		return "", fmt.Errorf("no release asset for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	asset := releaseAsset()
	return updateInstallation(context.Background(), active, original, version, asset, suffix, githubReleases(version))
}

func releaseAsset() string {
	return "synod-" + runtime.GOOS + "-" + runtime.GOARCH + executableSuffix()
}

func executableSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func managedExecutable(suffix string) (string, os.FileInfo, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", nil, fmt.Errorf("find managed installation: %w", err)
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil {
		return "", nil, fmt.Errorf("resolve home directory: %w", err)
	}
	home, err = filepath.Abs(home)
	if err != nil {
		return "", nil, err
	}
	path := filepath.Join(home, ".local", "bin", "synod"+suffix)
	exe, err := os.Executable()
	if err != nil {
		return "", nil, err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", nil, fmt.Errorf("resolve running executable: %w", err)
	}
	if exe != path && (runtime.GOOS != "windows" || !strings.EqualFold(exe, path)) {
		return "", nil, fmt.Errorf("this command requires the managed installation at %q", path)
	}
	for _, dir := range []string{filepath.Dir(filepath.Dir(path)), filepath.Dir(path)} {
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() {
			return "", nil, fmt.Errorf("managed installation directory %q must be a regular directory", dir)
		}
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", nil, fmt.Errorf("managed executable %q must be a regular file", path)
	}
	running, err := os.Stat(exe)
	if err != nil || !os.SameFile(info, running) {
		return "", nil, fmt.Errorf("running executable does not match the managed installation at %q", path)
	}
	return path, info, nil
}

func updateInstallation(ctx context.Context, active string, original os.FileInfo, current, asset, suffix string, source releaseSource) (string, error) {
	// Windows can defer resolving a path's file ID until SameFile is called.
	// Capture it before any network I/O, then compare again under the lock.
	if err := checkExecutable(active, original); err != nil {
		return "", err
	}
	result, err := source.latest(ctx)
	if err != nil {
		return "", err
	}
	if !newerVersion(result.Tag, current) {
		return current, nil
	}

	dir := filepath.Dir(active)
	staged, err := source.stage(ctx, result, asset, dir)
	if err != nil {
		return "", err
	}
	defer os.Remove(staged.path)

	unlock, err := lockInstallation(dir)
	if err != nil {
		return "", err
	}
	defer unlock()
	if err := checkExecutable(active, original); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := activateUpdate(active, staged, current, suffix, runtime.GOOS == "windows"); err != nil {
		return "", err
	}
	return result.Tag, nil
}

func lockInstallation(dir string) (func(), error) {
	path := filepath.Join(dir, ".synod-maintenance.lock")
	if err := os.Mkdir(path, 0o700); err != nil {
		return nil, fmt.Errorf("could not lock installation at %q: %w", path, err)
	}
	return func() { os.Remove(path) }, nil
}

func checkExecutable(active string, original os.FileInfo) error {
	info, err := os.Lstat(active)
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(info, original) {
		return fmt.Errorf("managed executable %q changed; run the command again", active)
	}
	return nil
}

// The digest in the filename lets both launchers verify the active file
// without executing it. Prepare the receipt before the executable swap.
func installReceipt(active, digest string) string {
	return filepath.Join(filepath.Dir(active), ".synod-installed-"+digest)
}

func validReceipt(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() == 0
}

func reserveReceipt(path string) (bool, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) && validReceipt(path) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := file.Close(); err != nil {
		os.Remove(path)
		return false, err
	}
	return true, nil
}

func activateUpdate(active string, staged stagedRelease, current, suffix string, windows bool) error {
	dir := filepath.Join(filepath.Dir(active), backupDirectory)
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return fmt.Errorf("create backup directory: %w", err)
	}
	if err := checkBackupDirectory(dir); err != nil {
		return err
	}
	digest, err := fileChecksum(active)
	if err != nil {
		return fmt.Errorf("read previous executable: %w", err)
	}
	backup := filepath.Join(dir, "synod-"+current+"-"+digest+suffix)
	if _, err := os.Lstat(backup); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("cannot reserve backup path %q", backup)
	}
	if err := createBackupMarker(backup); err != nil {
		return fmt.Errorf("reserve managed backup %q: %w", backup, err)
	}
	keepMarker := false
	defer func() {
		if !keepMarker {
			os.Remove(backup + backupMarkerSuffix)
		}
	}()

	receipt := installReceipt(active, staged.digest)
	created, err := reserveReceipt(receipt)
	if err != nil {
		return fmt.Errorf("reserve installation receipt: %w", err)
	}
	defer func() {
		if created {
			os.Remove(receipt)
		}
	}()

	var saveErr error
	if windows {
		saveErr = os.Rename(active, backup)
	} else {
		saveErr = copyBackup(active, backup)
	}
	if saveErr != nil {
		return fmt.Errorf("save previous executable (close running Synod clients and retry if locked): %w", saveErr)
	}
	keepMarker = true
	if err := os.Rename(staged.path, active); err != nil {
		if windows {
			if restoreErr := os.Rename(backup, active); restoreErr != nil {
				return fmt.Errorf("activation and restoration failed; the previous executable is at %q: %w", backup, errors.Join(err, restoreErr))
			}
			keepMarker = false
		} else if os.Remove(backup) == nil {
			keepMarker = false
		}
		return fmt.Errorf("activate update (close running Synod clients and retry if locked): %w", err)
	}
	created = false
	if previous := installReceipt(active, digest); previous != receipt && validReceipt(previous) {
		os.Remove(previous)
	}
	return nil
}

func fileChecksum(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
