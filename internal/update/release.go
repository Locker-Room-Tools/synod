package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

const releaseMetadataURL = "https://api.github.com/repos/Locker-Room-Tools/synod/releases/latest"
const releaseDownloadURL = "https://github.com/Locker-Room-Tools/synod/releases/download"
const metadataLimit = 1 << 20
const executableLimit = 128 << 20

var stableVersion = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// IsStable reports whether tag identifies a stable Synod release.
func IsStable(tag string) bool {
	return stableVersion.MatchString(tag)
}

type releaseSource struct {
	version  string
	client   *http.Client
	metadata string
	download string
}

type release struct {
	Tag        string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name string `json:"name"`
	} `json:"assets"`
}

func githubReleases(version string) releaseSource {
	return releaseSource{
		version: version,
		client: &http.Client{
			Timeout: 90 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if req.URL.Scheme != "https" || len(via) >= 10 {
					return fmt.Errorf("invalid release download redirect")
				}
				return nil
			},
		},
		metadata: releaseMetadataURL,
		download: releaseDownloadURL,
	}
}

func (source releaseSource) latest(ctx context.Context) (release, error) {
	data, err := source.smallDownload(ctx, source.metadata, "release metadata", "application/vnd.github+json")
	if err != nil {
		return release{}, err
	}
	var result release
	if err := json.Unmarshal(data, &result); err != nil {
		return release{}, fmt.Errorf("invalid release metadata: %w", err)
	}
	if result.Draft || result.Prerelease || !IsStable(result.Tag) {
		return release{}, fmt.Errorf("latest GitHub release does not have a stable version tag")
	}
	return result, nil
}

type stagedRelease struct {
	path   string
	digest string
}

func (source releaseSource) stage(ctx context.Context, result release, asset, dir string) (stagedRelease, error) {
	for _, name := range []string{"checksums.txt", asset} {
		matches := 0
		for _, file := range result.Assets {
			if file.Name == name {
				matches++
			}
		}
		if matches != 1 {
			return stagedRelease{}, fmt.Errorf("release %s must include exactly one %s asset", result.Tag, name)
		}
	}

	base := source.download + "/" + result.Tag + "/"
	manifest, err := source.smallDownload(ctx, base+"checksums.txt", "checksums.txt", "")
	if err != nil {
		return stagedRelease{}, err
	}
	checksum, err := releaseChecksum(manifest, asset)
	if err != nil {
		return stagedRelease{}, err
	}

	response, err := source.get(ctx, base+asset, asset, "")
	if err != nil {
		return stagedRelease{}, err
	}
	defer response.Body.Close()
	file, err := os.CreateTemp(dir, ".synod-update-*")
	if err != nil {
		return stagedRelease{}, fmt.Errorf("stage executable: %w", err)
	}
	hash := sha256.New()
	count, writeErr := io.Copy(io.MultiWriter(file, hash), io.LimitReader(response.Body, executableLimit+1))
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil || count == 0 || count > executableLimit || hex.EncodeToString(hash.Sum(nil)) != checksum {
		os.Remove(file.Name())
		switch {
		case writeErr != nil:
			return stagedRelease{}, fmt.Errorf("download %s: %w", asset, writeErr)
		case closeErr != nil:
			return stagedRelease{}, fmt.Errorf("close staged executable: %w", closeErr)
		case count == 0 || count > executableLimit:
			return stagedRelease{}, fmt.Errorf("unexpected size for %s", asset)
		default:
			return stagedRelease{}, fmt.Errorf("checksum mismatch for %s", asset)
		}
	}
	if err := os.Chmod(file.Name(), 0o755); err != nil {
		os.Remove(file.Name())
		return stagedRelease{}, fmt.Errorf("prepare staged executable: %w", err)
	}
	return stagedRelease{path: file.Name(), digest: checksum}, nil
}

func (source releaseSource) smallDownload(ctx context.Context, url, name, accept string) ([]byte, error) {
	response, err := source.get(ctx, url, name, accept)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, metadataLimit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	if len(data) > metadataLimit {
		return nil, fmt.Errorf("%s exceeds the download size limit", name)
	}
	return data, nil
}

func (source releaseSource) get(ctx context.Context, url, name, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	req.Header.Set("User-Agent", "Synod/"+source.version)
	response, err := source.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", name, err)
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("download %s: HTTP %s", name, response.Status)
	}
	return response, nil
}

func releaseChecksum(manifest []byte, asset string) (string, error) {
	var wanted string
	for line := range strings.SplitSeq(string(manifest), "\n") {
		hash, name, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "  ")
		if !ok || name != asset {
			continue
		}
		if wanted != "" || !validChecksum(hash) {
			return "", fmt.Errorf("invalid or duplicate checksum for %s", asset)
		}
		wanted = hash
	}
	if wanted == "" {
		return "", fmt.Errorf("missing checksum for %s", asset)
	}
	return wanted, nil
}

func validChecksum(hash string) bool {
	if len(hash) != sha256.Size*2 || hash != strings.ToLower(hash) {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil
}

func newerVersion(candidate, current string) bool {
	return slices.CompareFunc(strings.Split(candidate[1:], "."), strings.Split(current[1:], "."), func(a, b string) int {
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return strings.Compare(a, b)
	}) > 0
}
