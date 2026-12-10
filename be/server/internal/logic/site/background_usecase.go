package site

import (
	"context"
	"time"

	"server/internal/consts"
	"server/internal/model"
	"server/internal/model/out/siteout"
	"server/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcache"
)

type sSiteBackgroundUsecase struct{}

func init() {
	service.RegisterSiteBackgroundUsecase(NewSiteBackgroundUsecase())
}

func NewSiteBackgroundUsecase() *sSiteBackgroundUsecase {
	return &sSiteBackgroundUsecase{}
}

func (s *sSiteBackgroundUsecase) Get(ctx context.Context) (*siteout.BackgroundGetOut, error) {
	background, err := s.loadBackgroundCache(ctx)
	if err != nil {
		return nil, err
	}
	if !background.Enabled || background.Image == "" {
		return &siteout.BackgroundGetOut{
			Enabled:        false,
			Image:          "",
			DarkImage:      "",
			DefaultSurface: background.DefaultSurface,
		}, nil
	}
	return &siteout.BackgroundGetOut{
		Enabled:        true,
		Image:          background.Image,
		DarkImage:      background.DarkImage,
		DefaultSurface: background.DefaultSurface,
	}, nil
}

func (s *sSiteBackgroundUsecase) loadBackgroundCache(ctx context.Context) (model.SiteBackgroundConfig, error) {
	cacheKey := service.SysCache().KeySiteConfigFullPath(ctx, consts.SiteConfigSiteBackground)
	value, err := gcache.GetOrSetFunc(ctx, cacheKey, func(ctx context.Context) (any, error) {
		return s.loadBackground(ctx)
	}, 10*time.Minute)
	if err != nil {
		return model.SiteBackgroundConfig{}, err
	}
	if background, ok := value.Val().(model.SiteBackgroundConfig); ok {
		return background, nil
	}
	return s.loadBackground(ctx)
}

func (s *sSiteBackgroundUsecase) loadBackground(ctx context.Context) (model.SiteBackgroundConfig, error) {
	var background model.SiteBackgroundConfig
	if err := service.SiteConfigDomain().GetByPath(ctx, consts.SiteConfigSiteBackground).Scan(&background); err != nil {
		return model.SiteBackgroundConfig{}, gerror.New("invalid site background config")
	}
	background = background.Normalized()
	if err := background.Validate(); err != nil {
		return model.SiteBackgroundConfig{}, err
	}
	return background, nil
}
