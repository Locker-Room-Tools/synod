package main

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	reloadSuffix = ".synod-reload"
	reloadHeader = "synod-reload-v1\n"
	digestOffset = len(reloadHeader) + 16
)

var errForeignMarker = errors.New("is not a Synod reload marker")

// A unique nonce distinguishes requests for identical configuration bytes.
type reloadMarker [digestOffset + sha256.Size]byte

type catalogCache struct {
	mu      sync.Mutex
	path    string
	text    string
	marker  *reloadMarker
	compact bool
}

func (cache *catalogCache) snapshot() (string, error) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	marker, err := readReloadMarker(cache.path + reloadSuffix)
	if err != nil && !errors.Is(err, errForeignMarker) {
		return "", err
	}
	if marker == nil || (cache.marker != nil && *marker == *cache.marker) {
		return cache.text, nil
	}

	text, _, err := loadSnapshot(cache.path, marker, cache.compact)
	if err != nil {
		return "", err
	}
	cache.text = text
	cache.marker = marker
	return text, nil
}

func loadSnapshot(path string, marker *reloadMarker, compact bool) (string, time.Duration, error) {
	data, err := readConfig(path)
	if err != nil {
		return "", 0, err
	}
	if marker != nil && sha256.Sum256(data) != [sha256.Size]byte(marker[digestOffset:]) {
		return "", 0, fmt.Errorf("configuration %q changed since reload; run synod reload again", path)
	}
	catalog, err := decodeConfig(path, data)
	if err != nil {
		return "", 0, err
	}
	payload, err := encodeCatalog(catalog, compact)
	if err != nil {
		return "", 0, fmt.Errorf("encode catalog: %w", err)
	}
	return string(payload), catalog.updateInterval, nil
}

func readReloadMarker(path string) (*reloadMarker, error) {
	marker := new(reloadMarker)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("inspect reload marker %q: %w", path, err)
	}
	if !info.Mode().IsRegular() || info.Size() != int64(len(marker)) {
		return nil, fmt.Errorf("%q %w", path, errForeignMarker)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read reload marker %q: %w", path, err)
	}
	defer file.Close()
	if _, err := io.ReadFull(file, marker[:]); err != nil {
		return nil, fmt.Errorf("read reload marker %q: %w", path, err)
	}
	if string(marker[:len(reloadHeader)]) != reloadHeader {
		return nil, fmt.Errorf("%q %w", path, errForeignMarker)
	}
	return marker, nil
}

func reload(path string) error {
	data, err := readConfig(path)
	if err != nil {
		return err
	}
	if _, err := decodeConfig(path, data); err != nil {
		return err
	}

	var marker reloadMarker
	copy(marker[:], reloadHeader)
	rand.Read(marker[len(reloadHeader):digestOffset])
	digest := sha256.Sum256(data)
	copy(marker[digestOffset:], digest[:])

	destination := path + reloadSuffix
	if err := publishReloadMarker(destination, marker); err != nil {
		return fmt.Errorf("write reload marker %q: %w", destination, err)
	}
	return nil
}

func publishReloadMarker(path string, marker reloadMarker) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".synod-reload-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	_, writeErr := file.Write(marker[:])
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		return errors.Join(writeErr, closeErr)
	}
	if _, err := readReloadMarker(path); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
