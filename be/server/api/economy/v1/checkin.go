package v1

import (
	"server/internal/model/in/economyin"
	"server/internal/model/out/economyout"

	"github.com/gogf/gf/v2/frame/g"
)

type DailyCheckinStatusReq struct {
	g.Meta `path:"/users/me/checkin" method:"get" tags:"Economy" summary:"获取每日签到状态与今日盲盒推荐"`
	economyin.DailyCheckinStatusInp
}

type DailyCheckinStatusRes struct {
	economyout.DailyCheckinStatusOut
}

type DailyCheckinReq struct {
	g.Meta `path:"/users/me/checkin" method:"post" tags:"Economy" summary:"执行每日签到并揭晓今日盲盒推荐"`
	economyin.DailyCheckinInp
}

type DailyCheckinRes struct {
	economyout.DailyCheckinStatusOut
}
