package weblib

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"WorkReport/common"

	"github.com/youcd/toolkit/log"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
)

var versionInfo = common.ReleaseVersion{}

var IsUpdated bool

func PasswordHash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func PasswordVerify(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func UpdateCheck(ctx *gin.Context) {
	if IsUpdated {
		ctx.JSON(200, NewSuccessResponse("更新完成，即将重启软件！", versionInfo))
		return
	}
	go func() {
		versionInfo = common.GetRelease()
	}()
	if versionInfo.TagName == "" {
		ctx.JSON(200, NewSuccessResponse("版本正在检测中...", versionInfo))
		return
	}
	if common.Version != versionInfo.TagName {
		var msg string
		if common.Version != "" {
			msg = fmt.Sprintf("有新版本可以更新!  当前版本%s,最新版本%s 点击更新", common.Version, versionInfo.TagName)
		} else {
			msg = fmt.Sprintf("有新版本可以更新!  最新版本%s 点击更新", versionInfo.TagName)
		}

		ctx.JSON(200, NewSuccessResponse(msg, versionInfo))
		return
	}

	ctx.JSON(200, NewEmptyDataSuccessResponse("已是最新版本"+common.Version))
}

var upgrade = websocket.Upgrader{
	// 允许所有CORS跨域访问
	CheckOrigin: func(_ *http.Request) bool {
		return true
	},
}

func Update(ctx *gin.Context) {
	wg := sync.WaitGroup{}
	client, err := upgrade.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		log.WithCtx(ctx.Request.Context()).Error(err)
		return
	}

	if err = client.WriteMessage(websocket.TextMessage, []byte("开始更新,请稍候...")); err != nil {
		log.WithCtx(ctx.Request.Context()).Error(err)
	}

	path, _ := os.Executable()

	wg.Add(2)

	go func() {
		if common.DownloadBar.State().CurrentPercent != 1 {
			common.DownloadFileProgress(versionInfo.DownloadUrl, path+".tmp")
		}
		if err = client.WriteMessage(websocket.TextMessage, []byte("更新完成，即将重启软件！")); err != nil {
			log.WithCtx(ctx.Request.Context()).Error(err)
		}
		IsUpdated = true
		wg.Done()
	}()

	go func() {
		defer wg.Done()
		for {
			time.Sleep(time.Millisecond * 100)
			if common.DownloadBar.State().CurrentPercent > 0 {
				if err = client.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("更新中...已完成%.2f%%", common.DownloadBar.State().CurrentPercent*100))); err != nil {
					log.WithCtx(ctx.Request.Context()).Error(err)
				}
			}
			if common.DownloadBar.State().CurrentPercent == 1 {
				if err = client.WriteMessage(websocket.TextMessage, []byte("更新完成，即将重启软件！")); err != nil {
					log.WithCtx(ctx.Request.Context()).Error(err)
				}
				log.WithCtx(ctx.Request.Context()).Info("开始重命名")
				if err = os.Rename(path+".tmp", path); err != nil {
					log.WithCtx(ctx.Request.Context()).Error(err)
					return
				}
				if err = client.WriteMessage(websocket.TextMessage, []byte("即将退出")); err != nil {
					log.WithCtx(ctx.Request.Context()).Error(err)
				}
				log.WithCtx(ctx.Request.Context()).Info("重命名成功")
				time.Sleep(time.Second * 30)
				log.WithCtx(ctx.Request.Context()).Info("即将退出")
				break
			}
		}
	}()
	wg.Wait()

	_ = client.Close()
	os.Exit(0)
}
