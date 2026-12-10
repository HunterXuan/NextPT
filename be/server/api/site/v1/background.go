package v1

import (
	"server/internal/model/out/siteout"

	"github.com/gogf/gf/v2/frame/g"
)

type BackgroundGetReq struct {
	g.Meta `path:"/background" method:"get" tags:"Site" summary:"获取站点背景图" noPerm:"true"`
}

type BackgroundGetRes struct {
	siteout.BackgroundGetOut
}
