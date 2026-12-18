package update

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	backupDirectory    = ".synod-backups"
	backupMarkerSuffix = ".managed"
)

func copyBackup(active, backup string) error {
	source, err := os.Open(active)
	if err != nil {
		return err
	}
	defer source.Close()

	file, err := os.OpenFile(backup, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, source)
	closeErr := file.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(backup)
		return errors.Join(copyErr, closeErr)
	}
	return nil
}

func checkBackupDirectory(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("backup path %q must be a regular directory", dir)
	}
	return nil
}

// An empty current version requests explicit cleanup, including the rollback copy.
func cleanupInstallation(active string, original os.FileInfo, suffix, current string) (int, error) {
	parent := filepath.Dir(active)
	dir := filepath.Join(parent, backupDirectory)
	if err := checkBackupDirectory(dir); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}

	unlock, err := lockInstallation(parent)
	if err != nil {
		return 0, err
	}
	defer unlock()
	if err := checkExecutable(active, original); err != nil {
		return 0, err
	}
	if err := checkBackupDirectory(dir); err != nil {
		return 0, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}

	// Each managed binary needs its own marker. Avoid hashing a lone backup.
	if current != "" && len(entries) < 4 {
		return 0, nil
	}
	var backups []string
	var keep, previous string
	for _, entry := range entries {
		tag, hash, ok := parseBackupName(entry.Name(), suffix)
		if !ok || (current != "" && !newerVersion(current, tag)) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return 0, err
		}
		if !info.Mode().IsRegular() || os.SameFile(info, original) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		managed, err := hasBackupMarker(path)
		if err != nil {
			return 0, err
		}
		if !managed {
			continue
		}
		actual, err := fileChecksum(path)
		if err != nil {
			return 0, fmt.Errorf("verify backup %q: %w", path, err)
		}
		if actual != hash {
			continue
		}
		backups = append(backups, path)
		if current != "" && (previous == "" || newerVersion(tag, previous)) {
			previous, keep = tag, path
		}
	}

	removed := 0
	for _, path := range backups {
		if path == keep {
			continue
		}
		if err := os.Remove(path); err != nil {
			if current != "" {
				continue
			}
			return removed, fmt.Errorf("remove backup %q (close running Synod clients and retry if locked): %w", path, err)
		}
		removed++
		if err := os.Remove(path + backupMarkerSuffix); err != nil {
			return removed, fmt.Errorf("remove backup marker: %w", err)
		}
	}
	return removed, nil
}

func parseBackupName(name, suffix string) (string, string, bool) {
	name, prefixOK := strings.CutPrefix(name, "synod-")
	name, suffixOK := strings.CutSuffix(name, suffix)
	tag, hash, separator := strings.Cut(name, "-")
	return tag, hash, prefixOK && suffixOK && separator && IsStable(tag) && validChecksum(hash)
}

func backupMarkerContents(backup string) string {
	return "synod-backup-v1\n" + filepath.Base(backup) + "\n"
}

func createBackupMarker(backup string) error {
	path := backup + backupMarkerSuffix
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := file.WriteString(backupMarkerContents(backup))
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(path)
	}
	return errors.Join(writeErr, closeErr)
}

func hasBackupMarker(backup string) (bool, error) {
	path := backup + backupMarkerSuffix
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect backup marker %q: %w", path, err)
	}
	want := backupMarkerContents(backup)
	if !info.Mode().IsRegular() || info.Size() != int64(len(want)) {
		return false, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("read backup marker %q: %w", path, err)
	}
	return string(data) == want, nil
}
