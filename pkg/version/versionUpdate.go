package version

import (
	"fmt"

	"github.com/cr4n5/HDU-KillCourse/client"
	"github.com/cr4n5/HDU-KillCourse/log"
	"github.com/cr4n5/HDU-KillCourse/vars"
	"golang.org/x/mod/semver"
)

// Check independently of the school login session. Never install files automatically.
func VersionUpdate() {
	release, err := client.NewClient(nil).GetReleases()
	if err != nil {
		log.Error("检查更新失败：", err)
		return
	}
	if !semver.IsValid(release.TagName) {
		log.Error("检查更新失败，发布标签不是有效版本号")
		return
	}
	if isNewer(release.TagName, vars.Version) {
		log.Info(fmt.Sprintf("发现新版本 %s，当前版本 %s。下载地址 %s", release.TagName, vars.Version, vars.LatestReleaseURL))
	}
}

func isNewer(latest, current string) bool {
	return semver.IsValid(latest) && semver.IsValid(current) && semver.Compare(latest, current) > 0
}
