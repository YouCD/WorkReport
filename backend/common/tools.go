package common

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/schollz/progressbar/v3"
	"github.com/tidwall/gjson"
	"github.com/youcd/toolkit/log"
)

const (
	// GitHubReleaseUrl GitHub 最新版本接口
	GitHubReleaseUrl = "https://api.github.com/repos/youcd/WorkReport/releases/latest"
)

// ProxyUrl 代理地址，可通过配置文件覆盖，默认值为 https://ghproxy.cn/
var ProxyUrl = "https://ghproxy.cn/"

var commands = map[string]string{
	"windows": "explorer.exe",
	"darwin":  "open",
	"linux":   "xdg-open",
}

//nolint:tagliatelle // GitHub API 返回字段是 snake_case, 不能重命名
type ReleaseVersion struct {
	TagName     string `json:"tag_name"`
	SwName      string `json:"sw_name"`
	DownloadUrl string `json:"download_url"`
}

func GetRelease() ReleaseVersion {
	// 系统类型
	OS := runtime.GOOS
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, GitHubReleaseUrl, nil)
	if err != nil {
		log.WithCtx(context.Background()).Error(err)
		return ReleaseVersion{}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.WithCtx(context.Background()).Error(err)
		return ReleaseVersion{}
	}
	defer func() { _ = resp.Body.Close() }()
	bytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.WithCtx(context.Background()).Error(err)
		return ReleaseVersion{}
	}
	count := gjson.Get(string(bytes), "assets.#").Int()
	vList := make([]ReleaseVersion, 0, int(count))
	var v ReleaseVersion
	for i := range count {
		v.TagName = gjson.Get(string(bytes), "tag_name").Str
		v.SwName = gjson.Get(string(bytes), fmt.Sprintf("assets.%d.name", i)).Str
		v.DownloadUrl = gjson.Get(string(bytes), fmt.Sprintf("assets.%d.browser_download_url", i)).Str
		vList = append(vList, v)
	}
	switch OS {
	case "linux":
		for _, v := range vList {
			if strings.Contains(v.SwName, "linux") {
				return v
			}
		}
	case "darwin":
		for _, v := range vList {
			if strings.Contains(v.SwName, "darwin") {
				return v
			}
		}
	case "windows":
		for _, v := range vList {
			if strings.Contains(v.SwName, "windows") {
				return v
			}
		}
	}
	return v
}

var DownloadBar = new(progressbar.ProgressBar)

func DownloadFileProgress(url, filename string) {
Download:
	if url == "" {
		log.WithCtx(context.Background()).Info("下载地址为空")
		return
	}
	log.WithCtx(context.Background()).Info("完整下载地址：", ProxyUrl+url)
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, ProxyUrl+url, nil)
	if err != nil {
		log.WithCtx(context.Background()).Error(err)
		goto Download
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		log.WithCtx(context.Background()).Error(err)
		goto Download
	}
	defer func() { _ = r.Body.Close() }()
	f, err := os.Create(filename)
	if err != nil {
		log.WithCtx(context.Background()).Error(err)
		return
	}
	// 更改权限
	err = f.Chmod(0o775)
	if err != nil {
		log.WithCtx(context.Background()).Error(err)
	}

	defer func() {
		_ = f.Close()
		log.WithCtx(context.Background()).Info("更新退出程序.....")
	}()
	DownloadBar = progressbar.DefaultBytes(
		r.ContentLength,
		"下载中",
	)
	_, _ = io.Copy(io.MultiWriter(f, DownloadBar), r.Body)
}

// OpenBrowser 运行时打开系统浏览器
func OpenBrowser(uri string) error {
	run, ok := commands[runtime.GOOS]
	if !ok {
		//nolint:err113 // 平台名来自 runtime.GOOS, 无法枚举成哨兵错误
		return fmt.Errorf("don't know how to open things on %s platform", runtime.GOOS)
	}

	cmd := exec.CommandContext(context.Background(), run, uri)
	//nolint:wrapcheck // exec.Cmd.Start 的错误已含进程与平台信息, 直接透传
	return cmd.Start()
}
