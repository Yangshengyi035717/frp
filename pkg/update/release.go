// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	repository     = "Yangshengyi035717/frp"
	releasesURL    = "https://api.github.com/repos/" + repository + "/releases/"
	latestURL      = releasesURL + "latest"
	maxReleaseSize = 1 << 20
	maxArchiveSize = 64 << 20
)

var (
	ErrNetwork     = errors.New("GitHub release request failed")
	ErrLimited     = errors.New("GitHub rate limit exceeded")
	ErrInvalid     = errors.New("invalid release information")
	ErrUnsupported = errors.New("unsupported update target")
	ErrMissing     = errors.New("release archive not found")
	ErrChecksum    = errors.New("release archive size or SHA-256 mismatch")
	ErrSave        = errors.New("cannot save or open the release archive next to the executable")
)

// Release identifies one published archive. URLs never come from the dashboard.
type Release struct {
	Version string // X.Y.Z-ui.N without the tag's leading v
	File    string
	SHA256  string // lowercase hex
	Size    int64
	assetID int64 // GitHub asset selected by Check, never supplied by the browser
}

// Compare orders canonical UI versions numerically, including the UI revision.
func Compare(left, right string) (int, error) {
	a, err := versionParts(left)
	if err != nil {
		return 0, err
	}
	b, err := versionParts(right)
	if err != nil {
		return 0, err
	}
	return slices.Compare(a[:], b[:]), nil
}

func versionParts(version string) ([4]uint32, error) {
	var parts [4]uint32
	core, ui, ok := strings.Cut(version, "-ui.")
	fields := strings.SplitN(core, ".", 4)
	if !ok || len(fields) != 3 {
		return parts, ErrInvalid
	}
	for i, field := range append(fields, ui) {
		n, err := strconv.ParseUint(field, 10, 32)
		if err != nil || strconv.FormatUint(n, 10) != field {
			return parts, ErrInvalid
		}
		parts[i] = uint32(n)
	}
	return parts, nil
}

func archiveFormat(product, goos, arch string) (string, error) {
	if arch != "amd64" || (product != "frpc" && product != "frps") {
		return "", ErrUnsupported
	}
	switch goos {
	case "windows":
		return "frp_%s_windows_amd64.zip", nil
	case "linux":
		return product + "_%s_linux_amd64.tar.gz", nil
	default:
		return "", ErrUnsupported
	}
}

func (r Release) validate(product, goos, arch string) error {
	format, err := archiveFormat(product, goos, arch)
	if err != nil {
		return err
	}
	if _, err := versionParts(r.Version); err != nil || r.File != fmt.Sprintf(format, r.Version) ||
		r.Size < 1 || r.Size > maxArchiveSize || len(r.SHA256) != 2*sha256.Size || strings.ToLower(r.SHA256) != r.SHA256 {
		return ErrInvalid
	}
	if _, err := hex.DecodeString(r.SHA256); err != nil {
		return ErrInvalid
	}
	return nil
}

func (r Release) verify(data []byte) error {
	sum := sha256.Sum256(data)
	return r.verifyDigest(int64(len(data)), sum[:])
}

func (r Release) verifyDigest(size int64, sum []byte) error {
	if size != r.Size || hex.EncodeToString(sum) != r.SHA256 {
		return ErrChecksum
	}
	return nil
}

func (r Release) url() string {
	return "https://github.com/" + repository + "/releases/download/v" + r.Version + "/" + r.File
}

// Check requests the latest stable release for a local binary. On ErrMissing,
// Version remains available for comparison with the installed version.
func Check(ctx context.Context, product, goos, arch string) (Release, error) {
	return githubClient{}.check(ctx, product, goos, arch)
}

// Download returns bytes only after checking both the size and the GitHub digest.
func Download(ctx context.Context, r Release) ([]byte, error) {
	return githubClient{}.download(ctx, r)
}

type githubClient struct {
	transport http.RoundTripper
}

func (c githubClient) check(ctx context.Context, product, goos, arch string) (Release, error) {
	format, err := archiveFormat(product, goos, arch)
	if err != nil {
		return Release{}, err
	}
	var data bytes.Buffer
	if _, err := c.get(ctx, latestURL, maxReleaseSize, &data, nil); err != nil {
		return Release{}, err
	}
	var latest struct {
		Tag        string `json:"tag_name"`
		Draft      *bool  `json:"draft"`
		Prerelease *bool  `json:"prerelease"`
		Assets     []struct {
			ID     int64  `json:"id"`
			Name   string `json:"name"`
			State  string `json:"state"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"`
			URL    string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if json.Unmarshal(data.Bytes(), &latest) != nil || latest.Draft == nil || *latest.Draft ||
		latest.Prerelease == nil || *latest.Prerelease || latest.Assets == nil {
		return Release{}, ErrInvalid
	}
	version, ok := strings.CutPrefix(latest.Tag, "v")
	if _, err := versionParts(version); !ok || err != nil {
		return Release{}, ErrInvalid
	}
	name := fmt.Sprintf(format, version)
	r := Release{Version: version}
	for _, asset := range latest.Assets {
		if asset.Name != name {
			continue
		}
		digest, ok := strings.CutPrefix(asset.Digest, "sha256:")
		if !ok || asset.ID <= 0 || asset.State != "uploaded" || r.File != "" {
			return Release{}, ErrInvalid
		}
		r.assetID = asset.ID
		r.File, r.Size, r.SHA256 = name, asset.Size, strings.ToLower(digest)
		if asset.URL != r.url() || r.validate(product, goos, arch) != nil {
			return Release{}, ErrInvalid
		}
	}
	if r.File == "" {
		return r, ErrMissing
	}
	return r, nil
}

func (c githubClient) download(ctx context.Context, r Release) ([]byte, error) {
	var buf bytes.Buffer
	if err := c.downloadTo(ctx, r, &buf, nil); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (c githubClient) downloadTo(ctx context.Context, r Release, dst io.Writer, progress func(int64)) error {
	// Fetch the selected asset by ID rather than resolving the tag again on
	// github.com. Only the fixed repository API and its release CDN are needed.
	if r.assetID <= 0 {
		return ErrInvalid
	}
	if r.validate("frpc", "windows", "amd64") != nil && r.validate("frpc", "linux", "amd64") != nil &&
		r.validate("frps", "linux", "amd64") != nil {
		return ErrInvalid
	}
	sum := sha256.New()
	endpoint := releasesURL + "assets/" + strconv.FormatInt(r.assetID, 10)
	n, err := c.get(ctx, endpoint, r.Size, io.MultiWriter(dst, sum), progress)
	if err != nil {
		return err
	}
	return r.verifyDigest(n, sum.Sum(nil))
}

func validAssetLocation(location string) bool {
	path, ok := strings.CutPrefix(location, "https://release-assets.githubusercontent.com/")
	if !ok || path == "" || strings.HasPrefix(path, "/") {
		return false
	}
	for _, ch := range path {
		if ch < '!' || ch > '~' || ch == '\\' || ch == '#' {
			return false
		}
	}
	return true
}

func (c githubClient) get(ctx context.Context, endpoint string, limit int64, dst io.Writer, progress func(int64)) (int64, error) {
	api := endpoint == latestURL
	timeout, accept, oversized := 3*time.Minute, "application/octet-stream", ErrChecksum
	if api {
		timeout, accept, oversized = 30*time.Second, "application/vnd.github+json", ErrInvalid
	}
	client := http.Client{
		Transport: c.transport,
		Timeout:   timeout,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if api || len(via) != 1 || !validAssetLocation(next.Response.Header.Get("Location")) {
				return http.ErrUseLastResponse
			}
			next.Header.Del("Referer")
			return nil
		},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, ErrInvalid
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "frp-dashboard")
	resp, err := client.Do(req)
	if err != nil {
		// Do not propagate URLs containing signed query parameters.
		return 0, ErrNetwork
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusTooManyRequests ||
		(resp.StatusCode == http.StatusForbidden && (api || resp.Header.Get("X-RateLimit-Remaining") == "0")):
		return 0, ErrLimited
	case resp.StatusCode/100 == 3:
		return 0, ErrInvalid
	case resp.StatusCode != http.StatusOK:
		return 0, ErrNetwork
	case resp.ContentLength > limit:
		return 0, oversized
	}
	// Count only successful writes, and never send the extra probe byte to disk.
	src := io.LimitReader(resp.Body, limit+1)
	buf := make([]byte, 32<<10)
	var received int64
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			received += int64(n)
			if received > limit {
				return 0, oversized
			}
			if written, err := dst.Write(buf[:n]); err != nil || written != n {
				return 0, ErrSave
			}
			if progress != nil {
				progress(received)
			}
		}
		if readErr == io.EOF {
			return received, nil
		}
		if readErr != nil {
			return 0, ErrNetwork
		}
	}
}
