package site

import (
	"context"

	v1 "server/api/site/v1"
	"server/internal/service"
)

func (c *ControllerV1) BackgroundGet(ctx context.Context, req *v1.BackgroundGetReq) (res *v1.BackgroundGetRes, err error) {
	out, err := service.SiteBackgroundUsecase().Get(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.BackgroundGetRes{BackgroundGetOut: *out}, nil
}
