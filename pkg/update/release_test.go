// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package update

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

const (
	fixtureAPI     = "https://api.github.com/repos/Yangshengyi035717/frp/releases/latest"
	fixtureAsset   = "https://api.github.com/repos/Yangshengyi035717/frp/releases/assets/42"
	fixtureVersion = "0.73.0-ui.10"
	fixtureRoot    = "https://github.com/Yangshengyi035717/frp/releases/download/v" + fixtureVersion + "/"
	fixtureCDN     = "https://release-assets.githubusercontent.com/github-production-release-asset/1?sig=test%2Fonly"
	fixtureZIP     = "frp_0.73.0-ui.10_windows_amd64.zip"
	fixtureServer  = "frps_0.73.0-ui.10_linux_amd64.tar.gz"
	fixtureClient  = "frpc_0.73.0-ui.10_linux_amd64.tar.gz"
	fixtureHash    = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" // abc
)

func TestCompareReleaseVersions(t *testing.T) {
	for version, want := range map[string]int{
		"0.73.0-ui.10": 0, "0.73.0-ui.9": -1, "0.73.0-ui.11": 1, "0.72.99-ui.999": -1,
		"0.73.1-ui.0": 1, "0.100.0-ui.0": 1, "1.0.0-ui.0": 1, "0.73.0-ui.4294967295": 1,
	} {
		if got, err := Compare(version, fixtureVersion); err != nil || got != want {
			t.Errorf("Compare(%q) = %d, %v; want %d", version, got, err, want)
		}
	}
	for _, version := range []string{
		"", "0.73.0", "0.73-ui.10", "1.2.3.4-ui.10", "v0.73.0-ui.10", "0.73.0-ui.010", "00.73.0-ui.1",
		"0.73.0-ui.4294967296", "0.73.0-ui.+1", "0.73.0-ui.1-beta", "0.73.0-ui.10/other", "0.73.0-ui.1 ",
	} {
		_, left := Compare(version, fixtureVersion)
		_, right := Compare(fixtureVersion, version)
		if !errors.Is(left, ErrInvalid) || !errors.Is(right, ErrInvalid) {
			t.Errorf("accepted invalid version %q", version)
		}
	}
}

type githubRoundTrip func(*http.Request) (*http.Response, error)

func (f githubRoundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type githubReply struct {
	url    string
	status int
	body   string // Location for redirects
}

func mockGitHub(t *testing.T, replies ...githubReply) githubClient {
	t.Helper()
	t.Cleanup(func() {
		if len(replies) != 0 {
			t.Errorf("%d expected requests not made", len(replies))
		}
	})
	return githubClient{transport: githubRoundTrip(func(req *http.Request) (*http.Response, error) {
		if len(replies) == 0 || req.Method != http.MethodGet || req.URL.String() != replies[0].url {
			t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
		}
		if _, ok := req.Context().Deadline(); !ok || req.URL.User != nil || req.Header.Get("Authorization") != "" ||
			req.Header.Get("Cookie") != "" || req.Header.Get("Referer") != "" {
			t.Fatal("request missing timeout or including private headers")
		}
		reply := replies[0]
		if reply.url == fixtureAsset && req.Header.Get("Accept") != "application/octet-stream" {
			t.Fatal("expected the binary asset, not its metadata")
		}
		replies = replies[1:]
		header := make(http.Header)
		if reply.status/100 == 3 {
			header.Set("Location", reply.body)
			reply.body = ""
		}
		return &http.Response{
			StatusCode: reply.status, Header: header, ContentLength: -1,
			Body: io.NopCloser(strings.NewReader(reply.body)),
		}, nil
	})}
}

func fixtureLatest(files ...string) string {
	assets := make([]string, 0, len(files))
	for _, file := range files {
		assets = append(assets, fmt.Sprintf(`{"id":42,"name":%q,"state":"uploaded","size":3,"digest":"sha256:%s","browser_download_url":%q}`,
			file, strings.ToUpper(fixtureHash), fixtureRoot+file))
	}
	return fmt.Sprintf(`{"tag_name":"v%s","draft":false,"prerelease":false,"assets":[%s]}`, fixtureVersion, strings.Join(assets, ","))
}

func TestCheckAndDownloadRelease(t *testing.T) {
	latest := fixtureLatest(fixtureZIP, fixtureServer, fixtureClient, "frpc-desktop_0.73.0-ui.10_windows_amd64.zip")
	for _, tc := range []struct{ product, goos, file string }{
		{"frpc", "windows", fixtureZIP}, {"frps", "windows", fixtureZIP},
		{"frpc", "linux", fixtureClient}, {"frps", "linux", fixtureServer},
	} {
		t.Run(tc.product+"/"+tc.goos, func(t *testing.T) {
			c := mockGitHub(t, githubReply{fixtureAPI, 200, latest}, githubReply{fixtureAsset, 302, fixtureCDN},
				githubReply{fixtureCDN, 200, "abc"})
			r, err := c.check(t.Context(), tc.product, tc.goos, "amd64")
			want := Release{Version: fixtureVersion, File: tc.file, Size: 3, SHA256: fixtureHash, assetID: 42}
			if err != nil || r != want {
				t.Fatalf("got %+v, %v; want %+v", r, err, want)
			}
			if data, err := c.download(t.Context(), r); err != nil || string(data) != "abc" {
				t.Fatalf("download: %q, %v", data, err)
			}
		})
	}
}

func TestCheckMissingOrUnsupportedRelease(t *testing.T) {
	c := mockGitHub(t, githubReply{fixtureAPI, 200, fixtureLatest(fixtureZIP, fixtureServer)})
	r, err := c.check(t.Context(), "frpc", "linux", "amd64")
	if !errors.Is(err, ErrMissing) || r != (Release{Version: fixtureVersion}) {
		t.Fatalf("missing: %+v, %v", r, err)
	}
	for _, target := range [][3]string{{"frps", "linux", "arm64"}, {"frpc", "darwin", "amd64"}, {"desktop", "windows", "amd64"}} {
		if _, err := c.check(t.Context(), target[0], target[1], target[2]); !errors.Is(err, ErrUnsupported) {
			t.Errorf("target %v: %v", target, err)
		}
	}
}

func TestCheckRejectsInvalidReleases(t *testing.T) {
	valid := fixtureLatest(fixtureZIP)
	for _, tc := range []struct {
		status int
		body   string
		want   error
	}{
		{403, "", ErrLimited}, {429, "", ErrLimited}, {500, "", ErrNetwork}, {302, fixtureCDN, ErrInvalid},
		{200, "{", ErrInvalid}, {200, valid + strings.Repeat(" ", 1<<20), ErrInvalid},
		{200, fixtureLatest(fixtureZIP, fixtureZIP), ErrInvalid},
		{200, strings.Replace(valid, `"draft":false`, `"draft":true`, 1), ErrInvalid},
		{200, strings.Replace(valid, `"draft":false,`, "", 1), ErrInvalid},
		{200, strings.Replace(valid, `"prerelease":false`, `"prerelease":true`, 1), ErrInvalid},
		{200, strings.Replace(valid, "v0.73", "0.73", 1), ErrInvalid},
		{200, strings.Replace(valid, "ui.10", "ui.010", 1), ErrInvalid},
		{200, strings.Replace(valid, "uploaded", "new", 1), ErrInvalid},
		{200, strings.Replace(valid, `"id":42,`, "", 1), ErrInvalid},
		{200, strings.Replace(valid, `"id":42`, `"id":-1`, 1), ErrInvalid},
		{200, strings.Replace(valid, `"size":3`, `"size":0`, 1), ErrInvalid},
		{200, strings.Replace(valid, `"size":3`, `"size":67108865`, 1), ErrInvalid},
		{200, strings.Replace(valid, "sha256:", "sha512:", 1), ErrInvalid},
		{200, strings.Replace(valid, strings.ToUpper(fixtureHash), strings.Repeat("z", 64), 1), ErrInvalid},
		{200, strings.Replace(valid, fixtureRoot, "https://example.org/", 1), ErrInvalid},
	} {
		c := mockGitHub(t, githubReply{fixtureAPI, tc.status, tc.body})
		if _, err := c.check(t.Context(), "frps", "windows", "amd64"); !errors.Is(err, tc.want) {
			t.Errorf("status %d, body %.300s: got %v, want %v", tc.status, tc.body, err, tc.want)
		}
	}
}

func TestDownloadRejectsUnexpectedInputAndRedirects(t *testing.T) {
	r := Release{Version: fixtureVersion, File: fixtureZIP, SHA256: fixtureHash, Size: 3, assetID: 42}
	for _, bad := range []Release{
		{Version: fixtureVersion, File: fixtureZIP, SHA256: fixtureHash, Size: 3},
		{Version: fixtureVersion + "/..", File: fixtureZIP, SHA256: fixtureHash, Size: 3, assetID: 42},
		{Version: fixtureVersion, File: fixtureZIP + "?query", SHA256: fixtureHash, Size: 3, assetID: 42},
		{Version: fixtureVersion, File: fixtureZIP, SHA256: fixtureHash, Size: 64<<20 + 1, assetID: 42},
		{Version: fixtureVersion, File: fixtureZIP, SHA256: "bad", Size: 3, assetID: 42},
	} {
		if b, err := mockGitHub(t).download(t.Context(), bad); b != nil || !errors.Is(err, ErrInvalid) {
			t.Errorf("accepted invalid release %+v", bad)
		}
	}
	for _, dest := range []string{
		"https://example.org/", "http://release-assets.githubusercontent.com/a", "//release-assets.githubusercontent.com/a",
		"https://release-assets.githubusercontent.com.evil.example/a", "https://user@release-assets.githubusercontent.com/a",
		"https://release-assets.githubusercontent.com:443/a", "https://release-assets.githubusercontent.com//other", fixtureCDN + "#fragment",
	} {
		c := mockGitHub(t, githubReply{fixtureAsset, 302, dest})
		if b, err := c.download(t.Context(), r); b != nil || !errors.Is(err, ErrInvalid) {
			t.Errorf("redirect to %s: %v", dest, err)
		}
	}
	c := mockGitHub(t, githubReply{fixtureAsset, 307, fixtureCDN}, githubReply{fixtureCDN, 302, fixtureCDN})
	if b, err := c.download(t.Context(), r); b != nil || !errors.Is(err, ErrInvalid) {
		t.Errorf("second redirect: %v", err)
	}
	for _, body := range []string{"ab", "bad", "abcd"} {
		c := mockGitHub(t, githubReply{fixtureAsset, 200, body})
		if b, err := c.download(t.Context(), r); b != nil || !errors.Is(err, ErrChecksum) {
			t.Errorf("corrupt body %q: %v", body, err)
		}
	}
}

func TestLiveGitHubRelease(t *testing.T) {
	if os.Getenv("FRP_UPDATE_LIVE") != "1" {
		t.Skip("set FRP_UPDATE_LIVE=1 to download the latest public Windows release")
	}
	r, err := Check(t.Context(), "frpc", "windows", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Download(t.Context(), r); err != nil {
		t.Fatal(err)
	}
	t.Logf("verified %s (%d bytes)", r.File, r.Size)
}
