package catalog

import (
	"context"

	v1 "server/api/catalog/v1"
	"server/internal/library/contexts"
	"server/internal/service"
)

func (c *ControllerV1) TorrentRelatedList(ctx context.Context, req *v1.TorrentRelatedListReq) (res *v1.TorrentRelatedListRes, err error) {
	out, err := service.CatalogTorrentUsecase().ListRelated(ctx, contexts.GetActor(ctx), req.TorrentRelatedListInp)
	if err != nil {
		return nil, err
	}
	return &v1.TorrentRelatedListRes{TorrentRelatedListOut: *out}, nil
}
