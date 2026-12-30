package version

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cr4n5/HDU-KillCourse/client"
	"github.com/cr4n5/HDU-KillCourse/vars"
)

const manifestName = "SHA256SUMS.txt"

type releasePlan struct {
	tag           string
	exe, manifest client.ReleaseAsset
}

// Match exactly one asset for this tag and architecture. Download URLs are
// constructed locally so release metadata cannot select an arbitrary host.
func planRelease(r *client.GetReleasesResp) (releasePlan, error) {
	var p releasePlan
	if r.Draft || r.Prerelease || !isNewer(r.TagName, vars.Version) || len(r.TagName) > 100 {
		return p, errors.New("发布版本无效")
	}
	p.tag = r.TagName
	find := func(name string, maxSize int64) (client.ReleaseAsset, error) {
		var found client.ReleaseAsset
		for _, a := range r.Assets {
			if a.Name != name {
				continue
			}
			if found.Name != "" || a.State != "uploaded" || a.Size <= 0 || a.Size > maxSize {
				return found, errors.New("附件重复、未就绪或大小异常")
			}
			if a.Digest != "" && (!strings.HasPrefix(a.Digest, "sha256:") || !validHash(a.Digest[7:])) {
				return found, errors.New("GitHub 附件摘要格式错误")
			}
			found = a
		}
		if found.Name == "" {
			return found, fmt.Errorf("未找到 %s", name)
		}
		return found, nil
	}
	var err error
	p.exe, err = find("HDU-KillCourse-"+r.TagName+"-windows-amd64.exe", 128<<20)
	if err != nil {
		return p, err
	}
	p.manifest, err = find(manifestName, 64<<10)
	return p, err
}

func validHash(s string) bool {
	if len(s) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func checksum(data []byte, name string) (string, error) {
	var result string
	for _, line := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || strings.TrimPrefix(fields[1], "*") != name {
			continue
		}
		if result != "" || len(fields) != 2 || !validHash(fields[0]) {
			return "", errors.New("SHA-256 清单包含重复或无效记录")
		}
		result = strings.ToLower(fields[0])
	}
	if result == "" {
		return "", errors.New("清单中没有对应 EXE 的 SHA-256")
	}
	return result, nil
}

func assetClient() *http.Client {
	return &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) < 5 && req.URL.Scheme == "https" && req.URL.User == nil {
			switch req.URL.Host {
			case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
				return nil
			}
		}
		return http.ErrUseLastResponse
	}}
}

func download(ctx context.Context, h *http.Client, tag string, a client.ReleaseAsset, w io.Writer) (string, error) {
	url := vars.RepositoryURL + "/releases/download/" + tag + "/" + a.Name
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "HDU-KillCourse/"+vars.Version)
	req.Header.Set("Accept-Encoding", "identity")
	resp, err := h.Do(req)
	if err != nil {
		return "", errors.New("下载失败，请检查网络后重试")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载 %s 时收到 HTTP %d", a.Name, resp.StatusCode)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != a.Size {
		return "", errors.New("下载文件长度不符")
	}
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, hash), io.LimitReader(resp.Body, a.Size+1))
	if err != nil {
		return "", errors.New("下载中断或磁盘写入失败")
	}
	if n != a.Size {
		return "", errors.New("附件大小与发布信息不一致")
	}
	sum := hex.EncodeToString(hash.Sum(nil))
	if a.Digest != "" && !strings.EqualFold(a.Digest, "sha256:"+sum) {
		return "", errors.New("GitHub 附件 SHA-256 校验失败")
	}
	return sum, nil
}

func update(path string, p releasePlan, h *http.Client, out io.Writer) error {
	self, err := os.Lstat(path)
	if err != nil || !self.Mode().IsRegular() {
		return errors.New("当前程序路径不可用")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var manifest bytes.Buffer
	if _, err := download(ctx, h, p.tag, p.manifest, &manifest); err != nil {
		return err
	}
	expected, err := checksum(manifest.Bytes(), p.exe.Name)
	if err != nil {
		return err
	}
	if p.exe.Digest != "" && !strings.EqualFold(p.exe.Digest, "sha256:"+expected) {
		return errors.New("SHA-256 清单与 GitHub 发布摘要不一致")
	}

	f, err := os.CreateTemp(filepath.Dir(path), ".hdu-update-*.tmp")
	if err != nil {
		return fmt.Errorf("不能写入程序目录：%w", err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	actual, err := download(ctx, h, p.tag, p.exe, f)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if actual != expected {
		return errors.New("EXE 的 SHA-256 校验失败")
	}
	if current, err := os.Lstat(path); err != nil || !os.SameFile(self, current) {
		return errors.New("下载期间原程序已被更换，请重新启动")
	}
	fmt.Fprintln(out, "SHA-256 校验通过，正在安装。")
	return install(path, tmp, expected, out)
}
