// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package economy

import (
	"context"

	"server/api/economy/v1"
)

type IEconomyV1 interface {
	BonusLogs(ctx context.Context, req *v1.BonusLogsReq) (res *v1.BonusLogsRes, err error)
	HourlyBonus(ctx context.Context, req *v1.HourlyBonusReq) (res *v1.HourlyBonusRes, err error)
	DailyCheckinStatus(ctx context.Context, req *v1.DailyCheckinStatusReq) (res *v1.DailyCheckinStatusRes, err error)
	DailyCheckin(ctx context.Context, req *v1.DailyCheckinReq) (res *v1.DailyCheckinRes, err error)
	ShopProductList(ctx context.Context, req *v1.ShopProductListReq) (res *v1.ShopProductListRes, err error)
	ShopOrderCreate(ctx context.Context, req *v1.ShopOrderCreateReq) (res *v1.ShopOrderCreateRes, err error)
	ShopOrderList(ctx context.Context, req *v1.ShopOrderListReq) (res *v1.ShopOrderListRes, err error)
}
