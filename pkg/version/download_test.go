package version

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cr4n5/HDU-KillCourse/client"
	"github.com/cr4n5/HDU-KillCourse/vars"
)

func TestConfirm(t *testing.T) {
	for input, want := range map[string]bool{"y\n": true, " Y \r\n": true, "yes\n": true, "\n": false, "Y": false, "": false, "n\n": false, "maybe\n": false} {
		if confirm(bufio.NewReader(strings.NewReader(input)), io.Discard, 500) != want {
			t.Errorf("input %q", input)
		}
	}
}

func TestManifest(t *testing.T) {
	sum := strings.Repeat("a", 64)
	line := sum + "  file.exe\r\n"
	for _, tc := range []struct {
		input string
		ok    bool
	}{
		{"\ufeff" + line + sum + "  file.zip", true},
		{strings.ToUpper(sum) + " *file.exe", true},
		{line + line, false},
		{sum + "  other.exe", false},
		{sum + "  ../file.exe", false},
		{"invalid  file.exe", false},
		{"", false},
	} {
		got, err := checksum([]byte(tc.input), "file.exe")
		if tc.ok != (err == nil) || (tc.ok && got != sum) {
			t.Errorf("bad checksum result for %q", tc.input)
		}
	}
}

func TestAssetRedirect(t *testing.T) {
	for uri, want := range map[string]bool{
		"https://release-assets.githubusercontent.com/file":                 true,
		"http://release-assets.githubusercontent.com/file":                  false,
		"https://release-assets.githubusercontent.com.example.invalid/file": false,
		"https://user@objects.githubusercontent.com/file":                   false,
		"https://example.invalid/file":                                      false,
	} {
		u, _ := url.Parse(uri)
		if (assetClient().CheckRedirect(&http.Request{URL: u}, nil) == nil) != want {
			t.Errorf("redirect %s", uri)
		}
	}
}

func fixture() *client.GetReleasesResp {
	return &client.GetReleasesResp{TagName: "v99.0.0", Assets: []client.ReleaseAsset{
		{Name: "HDU-KillCourse-v99.0.0-windows-amd64.exe", State: "uploaded", Size: 4},
		{Name: manifestName, State: "uploaded", Size: 256},
	}}
}

func TestRejectRelease(t *testing.T) {
	for _, change := range []func(*client.GetReleasesResp){
		func(r *client.GetReleasesResp) { r.TagName = vars.Version },
		func(r *client.GetReleasesResp) { r.Prerelease = true },
		func(r *client.GetReleasesResp) { r.Draft = true },
		func(r *client.GetReleasesResp) { r.Assets = r.Assets[:1] },
		func(r *client.GetReleasesResp) { r.Assets = append(r.Assets, r.Assets[0]) },
		func(r *client.GetReleasesResp) { r.Assets[0].Size = 1 << 30 },
		func(r *client.GetReleasesResp) { r.Assets[0].State = "new" },
		func(r *client.GetReleasesResp) { r.Assets[0].Digest = "sha256:invalid" },
		func(r *client.GetReleasesResp) { r.Assets[0].Name = "other.exe" },
	} {
		r := fixture()
		change(r)
		if _, err := planRelease(r); err == nil {
			t.Errorf("accepted invalid release %+v", r)
		}
	}
}

type transport func(*http.Request) (*http.Response, error)

func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestFailedDownloadKeepsFiles(t *testing.T) {
	for _, mode := range []string{"hash", "size", "api", "status", "bad-image"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "original.exe")
			cfg := filepath.Join(dir, "config.json")
			for _, name := range []string{path, cfg} {
				if err := os.WriteFile(name, []byte("original"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			r := fixture()
			sum := fmt.Sprintf("%x", sha256.Sum256([]byte("data")))
			manifest := sum + "  " + r.Assets[0].Name + "\n"
			r.Assets[1].Size = int64(len(manifest))
			if mode == "api" {
				r.Assets[0].Digest = "sha256:" + strings.Repeat("0", 64)
			}
			p, err := planRelease(r)
			if err != nil {
				t.Fatal(err)
			}
			h := assetClient()
			h.Transport = transport(func(req *http.Request) (*http.Response, error) {
				base := vars.RepositoryURL + "/releases/download/v99.0.0/"
				body := "data"
				status := 200
				switch req.URL.String() {
				case base + manifestName:
					body = manifest
				case base + p.exe.Name:
					switch mode {
					case "hash":
						body = "oops"
					case "size":
						body = "truncated"
					case "status":
						status = 404
					case "api":
						t.Fatal("attempted download despite mismatched API digest")
					}
				default:
					t.Fatal("unexpected URL")
				}
				return &http.Response{Body: io.NopCloser(strings.NewReader(body)), ContentLength: -1, StatusCode: status}, nil
			})
			if update(path, p, h, io.Discard) == nil {
				t.Fatal("accepted invalid download")
			}
			for _, name := range []string{path, cfg} {
				if raw, err := os.ReadFile(name); err != nil || string(raw) != "original" {
					t.Fatal("lost original", err)
				}
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 2 {
				t.Fatal("unexpected leftovers", err)
			}
		})
	}
}
