package catalog

import (
	"context"

	v1 "server/api/catalog/v1"
	"server/internal/library/contexts"
	"server/internal/service"
)

func (c *ControllerV1) TorrentMetadataResolve(ctx context.Context, req *v1.TorrentMetadataResolveReq) (res *v1.TorrentMetadataResolveRes, err error) {
	out, err := service.CatalogMetadataUsecase().Resolve(ctx, contexts.GetActor(ctx), req.TorrentMetadataResolveInp)
	if err != nil {
		return nil, err
	}
	return &v1.TorrentMetadataResolveRes{TorrentMetadataResolveOut: *out}, nil
}
