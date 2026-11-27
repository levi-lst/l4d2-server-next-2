package controller

import (
	"errors"
	"io/fs"
	"mime"
	"net/http"

	"l4d2-manager-next/logic"

	"github.com/gin-gonic/gin"
)

func DownloadMap(c *gin.Context) {
	file, err := logic.OpenMapDownload(c.PostForm("map"))
	if err != nil {
		switch {
		case errors.Is(err, fs.ErrInvalid):
			FailWithError(c, http.StatusBadRequest, "地图名称无效或不是普通 VPK 文件")
		case errors.Is(err, fs.ErrNotExist):
			FailWithError(c, http.StatusNotFound, "地图文件不存在或未登记在地图列表中")
		case errors.Is(err, fs.ErrPermission):
			FailWithError(c, http.StatusForbidden, "没有权限读取地图文件")
		default:
			FailWithError(c, http.StatusInternalServerError, "读取地图文件失败: %v", err)
		}
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		FailWithError(c, http.StatusInternalServerError, "读取地图文件信息失败: %v", err)
		return
	}
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": info.Name()}))
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	http.ServeContent(c.Writer, c.Request, info.Name(), info.ModTime(), file)
}
