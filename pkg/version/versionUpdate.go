package version

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/cr4n5/HDU-KillCourse/client"
	"github.com/cr4n5/HDU-KillCourse/vars"
	"golang.org/x/mod/semver"
)

// VersionUpdate returns true only when the replacement process has started.
func VersionUpdate(input *bufio.Reader, out io.Writer) bool {
	fmt.Fprintln(out, "正在检查更新…")
	r, err := client.NewClient(nil).GetReleases()
	if err != nil {
		fmt.Fprintln(out, "无法检查更新，将继续使用当前版本。", err)
		return false
	}
	if r.Draft || r.Prerelease || !isNewer(r.TagName, vars.Version) {
		return false
	}
	fmt.Fprintf(out, "发现新版本 %s，当前版本 %s。\n%s\n", r.TagName, vars.Version, vars.LatestReleaseURL)
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		fmt.Fprintln(out, "当前平台请手动更新。")
		return false
	}
	p, err := planRelease(r)
	if err != nil {
		fmt.Fprintln(out, "无法自动更新，请查看发布页。", err)
		return false
	}
	if !confirm(input, out, p.exe.Size) {
		fmt.Fprintln(out, "本次已跳过更新。")
		return false
	}
	path, err := os.Executable()
	if err == nil {
		fmt.Fprintln(out, "正在下载并校验 SHA-256…")
		err = update(path, p, assetClient(), out)
	}
	if err != nil {
		fmt.Fprintln(out, "更新未完成，将继续运行当前版本。", err)
		return false
	}
	return true
}

func confirm(input *bufio.Reader, out io.Writer, size int64) bool {
	fmt.Fprintf(out, "下载 %.1f MiB 并替换当前程序后重启？配置将保留，旧程序会备份。输入 Y 确认，回车跳过 [y/N] ", float64(size)/(1<<20))
	line, err := input.ReadString('\n')
	if err != nil {
		return false
	}
	reply := strings.TrimSpace(line)
	return strings.EqualFold(reply, "y") || strings.EqualFold(reply, "yes")
}

func isNewer(latest, current string) bool {
	return semver.IsValid(latest) && semver.IsValid(current) && semver.Compare(latest, current) > 0
}
