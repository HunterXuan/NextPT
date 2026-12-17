package site

import (
	"context"

	v1 "server/api/site/v1"
	"server/internal/library/contexts"
	"server/internal/service"
)

func (c *ControllerV1) ChatMessageDelete(ctx context.Context, req *v1.ChatMessageDeleteReq) (res *v1.ChatMessageDeleteRes, err error) {
	err = service.SiteChatMessageUsecase().Delete(ctx, contexts.GetActor(ctx), req.ChatMessageDeleteInp)
	if err != nil {
		return nil, err
	}
	return &v1.ChatMessageDeleteRes{}, nil
}
