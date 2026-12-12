package economy

import (
	"context"

	v1 "server/api/economy/v1"
	"server/internal/library/contexts"
	"server/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/i18n/gi18n"
)

func (c *ControllerV1) DailyCheckin(ctx context.Context, req *v1.DailyCheckinReq) (res *v1.DailyCheckinRes, err error) {
	actor := contexts.GetActor(ctx)
	if actor == nil {
		return nil, gerror.New(gi18n.T(ctx, "iam.general.unauthorized"))
	}

	out, err := service.EconomyCheckinUsecase().Checkin(ctx, actor.Id)
	if err != nil {
		return nil, err
	}
	return &v1.DailyCheckinRes{DailyCheckinStatusOut: *out}, nil
}
