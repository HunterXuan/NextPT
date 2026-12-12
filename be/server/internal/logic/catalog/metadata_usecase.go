package catalog

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"server/internal/consts"
	libmetadata "server/internal/library/metadata"
	"server/internal/model"
	"server/internal/model/entity"
	"server/internal/model/in/catalogin"
	"server/internal/model/out/catalogout"
	"server/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/i18n/gi18n"
)

type sCatalogMetadataUsecase struct {
	tmdb    *libmetadata.TMDBProvider
	imdb    *libmetadata.IMDbProvider
	douban  *libmetadata.DoubanProvider
	bangumi *libmetadata.BangumiProvider
}

func init() {
	service.RegisterCatalogMetadataUsecase(NewCatalogMetadataUsecase())
}

func NewCatalogMetadataUsecase() *sCatalogMetadataUsecase {
	return &sCatalogMetadataUsecase{
		tmdb:    &libmetadata.TMDBProvider{},
		imdb:    &libmetadata.IMDbProvider{},
		douban:  &libmetadata.DoubanProvider{},
		bangumi: &libmetadata.BangumiProvider{},
	}
}

func (s *sCatalogMetadataUsecase) Search(ctx context.Context, actor *model.Actor, in catalogin.TorrentMetadataSearchInp) (*catalogout.TorrentMetadataSearchOut, error) {
	if actor == nil {
		return nil, gerror.New(gi18n.T(ctx, "catalog.general.unauthorized"))
	}
	if !slices.Contains(consts.CatalogMetadataTmdbTypes, in.TmdbType) {
		return nil, gerror.New(gi18n.T(ctx, "catalog.metadata.invalid_type"))
	}
	query := strings.TrimSpace(in.Query)
	if query == "" {
		return nil, gerror.New(gi18n.T(ctx, "catalog.metadata.query_required"))
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	out, err := s.tmdb.Search(ctx, query, in.TmdbType, s.metadataLanguage(ctx), page)
	if err != nil {
		return nil, gerror.Wrap(err, gi18n.T(ctx, "catalog.metadata.provider_failed"))
	}
	items := make([]catalogout.TorrentMetadataItem, 0, len(out.List))
	for i := range out.List {
		items = append(items, *s.metadataItemOut(&out.List[i]))
	}
	return &catalogout.TorrentMetadataSearchOut{
		List:         items,
		Page:         out.Page,
		TotalPages:   out.TotalPages,
		TotalResults: out.TotalResults,
	}, nil
}

func (s *sCatalogMetadataUsecase) GetTorrentMetadata(ctx context.Context, torrentId uint64) (*catalogout.TorrentMetadataOut, error) {
	meta, err := service.CatalogMetadataDomain().GetTorrentMeta(ctx, torrentId)
	if err != nil {
		return nil, err
	}
	out := &catalogout.TorrentMetadataOut{Sources: []catalogout.TorrentMetadataItem{}}
	if meta == nil {
		return out, nil
	}

	binding := s.bindingFromEntity(meta)
	originalBinding := binding
	var (
		imdbData    *catalogout.TorrentMetadataItem
		doubanData  *catalogout.TorrentMetadataItem
		bangumiData *catalogout.TorrentMetadataItem
	)

	// IMDb is the preferred mapping identity. Lower-priority providers are only
	// consulted for identity when neither a TMDB nor IMDb binding is available.
	if binding.TmdbId == "" && binding.ImdbId == "" && binding.DoubanId != "" {
		doubanData = s.getDoubanMetadata(ctx, binding.DoubanId)
		if doubanData != nil {
			binding.ImdbId = doubanData.ImdbId
		}
	}
	if binding.TmdbId == "" && binding.ImdbId == "" && binding.BangumiId != "" {
		bangumiData = s.getBangumiMetadata(ctx, binding.BangumiId)
		if bangumiData != nil {
			binding.ImdbId = bangumiData.ImdbId
		}
	}
	if binding.TmdbId == "" && binding.ImdbId != "" {
		binding = s.resolveTmdbByImdb(ctx, binding)
	}
	if binding.TmdbId == "" && doubanData != nil {
		binding = s.resolveTmdbByDouban(ctx, binding, doubanData)
	}

	var tmdbData *catalogout.TorrentMetadataItem
	if binding.TmdbId != "" && slices.Contains(consts.CatalogMetadataTmdbTypes, binding.TmdbType) {
		tmdbData = s.getTmdbMetadata(ctx, binding.TmdbId, binding.TmdbType)
		if tmdbData != nil && binding.ImdbId == "" {
			binding.ImdbId = tmdbData.ImdbId
		}
	}
	if binding.DoubanId != "" && doubanData == nil {
		doubanData = s.getDoubanMetadata(ctx, binding.DoubanId)
		if doubanData != nil && binding.ImdbId == "" {
			binding.ImdbId = doubanData.ImdbId
		}
	}
	if binding.BangumiId != "" && bangumiData == nil {
		bangumiData = s.getBangumiMetadata(ctx, binding.BangumiId)
		if bangumiData != nil && binding.ImdbId == "" {
			binding.ImdbId = bangumiData.ImdbId
		}
	}
	if binding.ImdbId != "" {
		imdbData = s.getImdbMetadata(ctx, binding.ImdbId)
	}

	if binding != originalBinding {
		if err := service.CatalogMetadataDomain().UpsertTorrentBinding(ctx, torrentId, binding); err != nil {
			g.Log().Warningf(ctx, "catalog metadata: update resolved binding for torrent %d failed: %v", torrentId, err)
		}
	}

	out.Binding = s.bindingOut(meta, binding)
	if tmdbData != nil {
		out.Sources = append(out.Sources, *tmdbData)
		out.Binding.TmdbRating = tmdbData.Rating
		if meta.TmdbRating != tmdbData.Rating {
			_ = service.CatalogMetadataDomain().UpdateTmdbRating(ctx, binding.TmdbId, binding.TmdbType, tmdbData.Rating)
		}
	}
	if imdbData != nil {
		out.Sources = append(out.Sources, *imdbData)
		out.Binding.ImdbRating = imdbData.Rating
		if meta.ImdbRating != imdbData.Rating {
			_ = service.CatalogMetadataDomain().UpdateImdbRating(ctx, binding.ImdbId, imdbData.Rating)
		}
	}
	if doubanData != nil {
		out.Sources = append(out.Sources, *doubanData)
		out.Binding.DoubanRating = doubanData.Rating
		if meta.DoubanRating != doubanData.Rating {
			_ = service.CatalogMetadataDomain().UpdateDoubanRating(ctx, binding.DoubanId, doubanData.Rating)
		}
	}
	if bangumiData != nil {
		out.Sources = append(out.Sources, *bangumiData)
		out.Binding.BangumiRating = bangumiData.Rating
		if meta.BangumiRating != bangumiData.Rating {
			_ = service.CatalogMetadataDomain().UpdateBangumiRating(ctx, binding.BangumiId, bangumiData.Rating)
		}
	}
	out.Data = s.mergeMetadata(tmdbData, imdbData, doubanData, bangumiData)
	if out.Data != nil && (out.Data.PosterUrl != "" || out.Data.BackdropUrl != "") {
		cachedPoster, cachedBackdrop := s.extraMediaUrls(meta)
		if cachedPoster != out.Data.PosterUrl || cachedBackdrop != out.Data.BackdropUrl {
			if err := service.CatalogMetadataDomain().UpdateTorrentMediaCache(ctx, torrentId, out.Data.PosterUrl, out.Data.BackdropUrl); err != nil {
				g.Log().Warningf(ctx, "catalog metadata: update media cache for torrent %d failed: %v", torrentId, err)
			}
		}
	}
	return out, nil
}

func (s *sCatalogMetadataUsecase) GetCachedTorrentMediaMap(ctx context.Context, torrentIds []uint64) map[uint64]model.CatalogTorrentMediaSummary {
	result := make(map[uint64]model.CatalogTorrentMediaSummary, len(torrentIds))
	if len(torrentIds) == 0 {
		return result
	}
	metaMap, err := service.CatalogMetadataDomain().ListTorrentMetaByTorrentIds(ctx, torrentIds)
	if err != nil || len(metaMap) == 0 {
		return result
	}
	hasRedis := !g.Cfg().MustGet(ctx, "redis").IsNil()
	locale := s.metadataLanguage(ctx)
	for torrentId, meta := range metaMap {
		posterUrl, backdropUrl := s.extraMediaUrls(&meta)
		if posterUrl == "" && hasRedis {
			if cached := s.cachedMetadataItem(ctx, &meta, locale); cached != nil {
				posterUrl = cached.PosterUrl
				if backdropUrl == "" {
					backdropUrl = cached.BackdropUrl
				}
				if posterUrl != "" || backdropUrl != "" {
					_ = service.CatalogMetadataDomain().UpdateTorrentMediaCache(ctx, torrentId, posterUrl, backdropUrl)
				}
			}
		}
		result[torrentId] = model.CatalogTorrentMediaSummary{
			CoverUrl:    posterUrl,
			BackdropUrl: backdropUrl,
			Rating:      s.preferredRating(&meta),
		}
	}
	return result
}

func (s *sCatalogMetadataUsecase) extraMediaUrls(meta *entity.CatalogTorrentMeta) (string, string) {
	if meta == nil || meta.Extra == nil || meta.Extra.IsNil() {
		return "", ""
	}
	posterUrl := strings.TrimSpace(meta.Extra.Get("posterUrl").String())
	backdropUrl := strings.TrimSpace(meta.Extra.Get("backdropUrl").String())
	return posterUrl, backdropUrl
}

func (s *sCatalogMetadataUsecase) preferredRating(meta *entity.CatalogTorrentMeta) float64 {
	if meta == nil {
		return 0
	}
	if meta.TmdbRating > 0 {
		return meta.TmdbRating
	}
	if meta.DoubanRating > 0 {
		return meta.DoubanRating
	}
	if meta.ImdbRating > 0 {
		return meta.ImdbRating
	}
	if meta.BangumiRating > 0 {
		return meta.BangumiRating
	}
	return 0
}

func (s *sCatalogMetadataUsecase) cachedMetadataItem(ctx context.Context, meta *entity.CatalogTorrentMeta, locale string) *catalogout.TorrentMetadataItem {
	if meta == nil {
		return nil
	}
	if meta.TmdbId != "" && slices.Contains(consts.CatalogMetadataTmdbTypes, meta.TmdbType) {
		if item := s.metadataFromCache(ctx, service.SysCache().KeyCatalogMetadataTmdb(ctx, meta.TmdbType, meta.TmdbId, locale)); item != nil && item.PosterUrl != "" {
			return item
		}
	}
	if meta.DoubanId != "" {
		if item := s.metadataFromCache(ctx, service.SysCache().KeyCatalogMetadataDouban(ctx, meta.DoubanId)); item != nil && item.PosterUrl != "" {
			return item
		}
	}
	if meta.BangumiId != "" {
		if item := s.metadataFromCache(ctx, service.SysCache().KeyCatalogMetadataBangumi(ctx, meta.BangumiId)); item != nil && item.PosterUrl != "" {
			return item
		}
	}
	if meta.ImdbId != "" {
		if item := s.metadataFromCache(ctx, service.SysCache().KeyCatalogMetadataImdb(ctx, meta.ImdbId)); item != nil && item.PosterUrl != "" {
			return item
		}
	}
	return nil
}

func (s *sCatalogMetadataUsecase) ResolveBinding(ctx context.Context, binding model.CatalogTorrentMetadataBinding) (model.CatalogTorrentMetadataBinding, error) {
	binding = binding.Normalized()
	if !binding.IsValid() {
		return binding, gerror.New(gi18n.T(ctx, "catalog.metadata.invalid_binding"))
	}
	var doubanData *catalogout.TorrentMetadataItem
	if binding.TmdbId == "" && binding.ImdbId == "" && binding.DoubanId != "" {
		doubanData = s.getDoubanMetadata(ctx, binding.DoubanId)
		if doubanData != nil {
			binding.ImdbId = doubanData.ImdbId
		}
	}
	if binding.TmdbId == "" && binding.ImdbId == "" && binding.BangumiId != "" {
		if data := s.getBangumiMetadata(ctx, binding.BangumiId); data != nil {
			binding.ImdbId = data.ImdbId
		}
	}
	if binding.TmdbId == "" && binding.ImdbId != "" {
		binding = s.resolveTmdbByImdb(ctx, binding)
	}
	if binding.TmdbId == "" && doubanData != nil {
		binding = s.resolveTmdbByDouban(ctx, binding, doubanData)
	}
	if !binding.IsValid() {
		return binding, gerror.New(gi18n.T(ctx, "catalog.metadata.invalid_binding"))
	}
	return binding, nil
}

func (s *sCatalogMetadataUsecase) resolveTmdbByImdb(ctx context.Context, binding model.CatalogTorrentMetadataBinding) model.CatalogTorrentMetadataBinding {
	cacheKey := service.SysCache().KeyCatalogMetadataResolveTmdb(ctx, "imdb", binding.ImdbId)
	if cached, hit := s.getResolvedTmdbCache(ctx, cacheKey); hit {
		if cached.TmdbId != "" {
			binding.TmdbId = cached.TmdbId
			binding.TmdbType = cached.TmdbType
		}
		return binding
	}
	tmdbId, tmdbType, err := s.tmdb.FindByIMDb(ctx, binding.ImdbId, s.metadataLanguage(ctx))
	if err != nil {
		g.Log().Warningf(ctx, "catalog metadata: resolve imdb %s failed: %v", binding.ImdbId, err)
		return binding
	}
	s.setResolvedTmdbCache(ctx, cacheKey, tmdbId, tmdbType)
	if tmdbId != "" {
		binding.TmdbId = tmdbId
		binding.TmdbType = tmdbType
	}
	return binding
}

func (s *sCatalogMetadataUsecase) getTmdbMetadata(ctx context.Context, tmdbId string, tmdbType string) *catalogout.TorrentMetadataItem {
	locale := s.metadataLanguage(ctx)
	data, err := s.loadMetadata(ctx,
		service.SysCache().KeyCatalogMetadataTmdb(ctx, tmdbType, tmdbId, locale),
		"catalog.metadata.tmdb.cacheTtl",
		7*24*time.Hour,
		func() (*libmetadata.Item, error) {
			return s.tmdb.Get(ctx, libmetadata.GetInput{ExternalId: tmdbId, MediaType: tmdbType, Locale: locale})
		},
	)
	if err != nil {
		g.Log().Warningf(ctx, "catalog metadata: resolve tmdb %s/%s failed: %v", tmdbType, tmdbId, err)
		return nil
	}
	return data
}

func (s *sCatalogMetadataUsecase) getImdbMetadata(ctx context.Context, imdbId string) *catalogout.TorrentMetadataItem {
	if !g.Cfg().MustGet(ctx, "catalog.metadata.imdb.enabled", true).Bool() {
		return nil
	}
	data, err := s.loadMetadata(ctx,
		service.SysCache().KeyCatalogMetadataImdb(ctx, imdbId),
		"catalog.metadata.imdb.cacheTtl",
		7*24*time.Hour,
		func() (*libmetadata.Item, error) {
			return s.imdb.Get(ctx, libmetadata.GetInput{ExternalId: imdbId})
		},
	)
	if err != nil {
		g.Log().Warningf(ctx, "catalog metadata: resolve imdb metadata %s failed: %v", imdbId, err)
		return nil
	}
	return data
}

func (s *sCatalogMetadataUsecase) getDoubanMetadata(ctx context.Context, doubanId string) *catalogout.TorrentMetadataItem {
	if !g.Cfg().MustGet(ctx, "catalog.metadata.douban.enabled", true).Bool() {
		return nil
	}
	data, err := s.loadMetadata(ctx,
		service.SysCache().KeyCatalogMetadataDouban(ctx, doubanId),
		"catalog.metadata.douban.cacheTtl",
		30*24*time.Hour,
		func() (*libmetadata.Item, error) {
			return s.douban.Get(ctx, libmetadata.GetInput{ExternalId: doubanId})
		},
	)
	if err != nil {
		g.Log().Warningf(ctx, "catalog metadata: resolve douban %s failed: %v", doubanId, err)
		return nil
	}
	return data
}

func (s *sCatalogMetadataUsecase) getBangumiMetadata(ctx context.Context, bangumiId string) *catalogout.TorrentMetadataItem {
	if !g.Cfg().MustGet(ctx, "catalog.metadata.bangumi.enabled", true).Bool() {
		return nil
	}
	data, err := s.loadMetadata(ctx,
		service.SysCache().KeyCatalogMetadataBangumi(ctx, bangumiId),
		"catalog.metadata.bangumi.cacheTtl",
		30*24*time.Hour,
		func() (*libmetadata.Item, error) {
			return s.bangumi.Get(ctx, libmetadata.GetInput{ExternalId: bangumiId})
		},
	)
	if err != nil {
		g.Log().Warningf(ctx, "catalog metadata: resolve bangumi %s failed: %v", bangumiId, err)
		return nil
	}
	return data
}

func (s *sCatalogMetadataUsecase) loadMetadata(
	ctx context.Context,
	cacheKey string,
	ttlConfigKey string,
	fallbackTtl time.Duration,
	load func() (*libmetadata.Item, error),
) (*catalogout.TorrentMetadataItem, error) {
	if cached := s.metadataFromCache(ctx, cacheKey); cached != nil {
		return cached, nil
	}
	providerData, err := load()
	if err != nil || providerData == nil {
		return nil, err
	}
	data := s.metadataItemOut(providerData)
	s.cacheMetadata(ctx, cacheKey, data, s.metadataCacheTtl(ctx, ttlConfigKey, fallbackTtl))
	return data, nil
}

func (s *sCatalogMetadataUsecase) metadataFromCache(ctx context.Context, cacheKey string) *catalogout.TorrentMetadataItem {
	value, err := g.Redis().Do(ctx, "GET", cacheKey)
	if err != nil || value.IsNil() {
		return nil
	}
	var cached catalogout.TorrentMetadataItem
	if json.Unmarshal(value.Bytes(), &cached) != nil {
		return nil
	}
	return &cached
}

func (s *sCatalogMetadataUsecase) cacheMetadata(ctx context.Context, cacheKey string, data *catalogout.TorrentMetadataItem, ttl time.Duration) {
	payload, err := json.Marshal(data)
	if err != nil {
		return
	}
	_, _ = g.Redis().Do(ctx, "SET", cacheKey, payload, "EX", int(ttl.Seconds()))
}

func (s *sCatalogMetadataUsecase) metadataCacheTtl(ctx context.Context, configKey string, fallback time.Duration) time.Duration {
	ttl := g.Cfg().MustGet(ctx, configKey, fallback.String()).Duration()
	if ttl <= 0 {
		return fallback
	}
	return ttl
}

func (s *sCatalogMetadataUsecase) metadataItemOut(data *libmetadata.Item) *catalogout.TorrentMetadataItem {
	if data == nil {
		return nil
	}
	return &catalogout.TorrentMetadataItem{
		Provider:      data.Provider,
		ProviderId:    data.ProviderId,
		TmdbType:      data.TmdbType,
		Title:         data.Title,
		OriginalTitle: data.OriginalTitle,
		Year:          data.Year,
		ReleaseDate:   data.ReleaseDate,
		Overview:      data.Overview,
		PosterUrl:     data.PosterUrl,
		BackdropUrl:   data.BackdropUrl,
		Rating:        data.Rating,
		Genres:        append([]string(nil), data.Genres...),
		ImdbId:        data.ImdbId,
	}
}

func (s *sCatalogMetadataUsecase) metadataLanguage(ctx context.Context) string {
	if language := strings.TrimSpace(gi18n.LanguageFromCtx(ctx)); language != "" {
		return language
	}
	return g.Cfg().MustGet(ctx, "i18n.default", "zh-CN").String()
}

func (s *sCatalogMetadataUsecase) bindingFromEntity(meta *entity.CatalogTorrentMeta) model.CatalogTorrentMetadataBinding {
	return model.CatalogTorrentMetadataBinding{
		ImdbId:    meta.ImdbId,
		DoubanId:  meta.DoubanId,
		BangumiId: meta.BangumiId,
		TmdbId:    meta.TmdbId,
		TmdbType:  meta.TmdbType,
	}.Normalized()
}

func (s *sCatalogMetadataUsecase) bindingOut(meta *entity.CatalogTorrentMeta, binding model.CatalogTorrentMetadataBinding) catalogout.TorrentMetadataBinding {
	return catalogout.TorrentMetadataBinding{
		ImdbId:        binding.ImdbId,
		ImdbRating:    meta.ImdbRating,
		DoubanId:      binding.DoubanId,
		DoubanRating:  meta.DoubanRating,
		BangumiId:     binding.BangumiId,
		BangumiRating: meta.BangumiRating,
		TmdbId:        binding.TmdbId,
		TmdbType:      binding.TmdbType,
		TmdbRating:    meta.TmdbRating,
	}
}

func (s *sCatalogMetadataUsecase) mergeMetadata(sources ...*catalogout.TorrentMetadataItem) *catalogout.TorrentMetadataItem {
	var merged *catalogout.TorrentMetadataItem
	for _, source := range sources {
		if source == nil {
			continue
		}
		if merged == nil {
			copy := *source
			copy.Genres = append([]string(nil), source.Genres...)
			merged = &copy
			continue
		}
		if merged.Title == "" {
			merged.Title = source.Title
		}
		if merged.OriginalTitle == "" {
			merged.OriginalTitle = source.OriginalTitle
		}
		if merged.Year == "" {
			merged.Year = source.Year
		}
		if merged.ReleaseDate == "" {
			merged.ReleaseDate = source.ReleaseDate
		}
		if merged.Overview == "" {
			merged.Overview = source.Overview
		}
		if merged.PosterUrl == "" {
			merged.PosterUrl = source.PosterUrl
		}
		if merged.BackdropUrl == "" {
			merged.BackdropUrl = source.BackdropUrl
		}
		if len(merged.Genres) == 0 {
			merged.Genres = append([]string(nil), source.Genres...)
		}
		if merged.ImdbId == "" {
			merged.ImdbId = source.ImdbId
		}
	}
	return merged
}

// Resolve 根据豆瓣 ID 或 IMDb ID 自动匹配对应的 TMDB 元数据（用于上传/编辑种子页一键关联）
func (s *sCatalogMetadataUsecase) Resolve(ctx context.Context, actor *model.Actor, in catalogin.TorrentMetadataResolveInp) (*catalogout.TorrentMetadataResolveOut, error) {
	if actor == nil {
		return nil, gerror.New(gi18n.T(ctx, "catalog.general.unauthorized"))
	}
	binding := model.CatalogTorrentMetadataBinding{
		DoubanId: strings.TrimSpace(in.DoubanId),
		ImdbId:   strings.ToLower(strings.TrimSpace(in.ImdbId)),
	}
	if binding.DoubanId == "" && binding.ImdbId == "" {
		return &catalogout.TorrentMetadataResolveOut{}, nil
	}

	var doubanData *catalogout.TorrentMetadataItem
	if binding.DoubanId != "" {
		doubanData = s.getDoubanMetadata(ctx, binding.DoubanId)
		if doubanData != nil && binding.ImdbId == "" {
			binding.ImdbId = doubanData.ImdbId
		}
	}
	if binding.ImdbId != "" {
		binding = s.resolveTmdbByImdb(ctx, binding)
	}
	if binding.TmdbId == "" && doubanData != nil {
		binding = s.resolveTmdbByDouban(ctx, binding, doubanData)
	}

	var tmdbData *catalogout.TorrentMetadataItem
	if binding.TmdbId != "" && slices.Contains(consts.CatalogMetadataTmdbTypes, binding.TmdbType) {
		tmdbData = s.getTmdbMetadata(ctx, binding.TmdbId, binding.TmdbType)
		if tmdbData != nil && binding.ImdbId == "" {
			binding.ImdbId = tmdbData.ImdbId
		}
	}

	out := &catalogout.TorrentMetadataResolveOut{
		Binding: catalogout.TorrentMetadataBinding{
			ImdbId:    binding.ImdbId,
			DoubanId:  binding.DoubanId,
			BangumiId: binding.BangumiId,
			TmdbId:    binding.TmdbId,
			TmdbType:  binding.TmdbType,
		},
		Data: tmdbData,
	}
	if tmdbData != nil {
		out.Binding.TmdbRating = tmdbData.Rating
	}
	if doubanData != nil {
		out.Binding.DoubanRating = doubanData.Rating
	}
	return out, nil
}

func (s *sCatalogMetadataUsecase) resolveTmdbByDouban(ctx context.Context, binding model.CatalogTorrentMetadataBinding, doubanData *catalogout.TorrentMetadataItem) model.CatalogTorrentMetadataBinding {
	if binding.TmdbId != "" || doubanData == nil {
		return binding
	}
	if strings.TrimSpace(g.Cfg().MustGet(ctx, "catalog.metadata.tmdb.token").String()) == "" {
		return binding
	}

	cacheKey := ""
	if binding.DoubanId != "" {
		cacheKey = service.SysCache().KeyCatalogMetadataResolveTmdb(ctx, "douban", binding.DoubanId)
		if cached, hit := s.getResolvedTmdbCache(ctx, cacheKey); hit {
			if cached.TmdbId != "" {
				binding.TmdbId = cached.TmdbId
				binding.TmdbType = cached.TmdbType
			}
			return binding
		}
	}

	queries := make([]string, 0, 2)
	if title := strings.TrimSpace(doubanData.Title); title != "" {
		queries = append(queries, title)
	}
	if orig := strings.TrimSpace(doubanData.OriginalTitle); orig != "" && !strings.EqualFold(orig, doubanData.Title) {
		queries = append(queries, orig)
	}
	if len(queries) == 0 {
		return binding
	}

	mediaTypes := []string{consts.CatalogMetadataTmdbTypeMovie, consts.CatalogMetadataTmdbTypeTv}
	if doubanData.TmdbType == consts.CatalogMetadataTmdbTypeTv {
		mediaTypes = []string{consts.CatalogMetadataTmdbTypeTv, consts.CatalogMetadataTmdbTypeMovie}
	}
	locale := s.metadataLanguage(ctx)

	hadSuccessResponse := false
	for _, mediaType := range mediaTypes {
		for _, q := range queries {
			res, err := s.tmdb.Search(ctx, q, mediaType, locale, 1)
			if err != nil || res == nil {
				continue
			}
			hadSuccessResponse = true
			if len(res.List) == 0 {
				continue
			}
			if matched := pickBestTmdbMatchForDouban(res.List, doubanData); matched != nil {
				binding.TmdbId = matched.ProviderId
				binding.TmdbType = mediaType
				if cacheKey != "" {
					s.setResolvedTmdbCache(ctx, cacheKey, binding.TmdbId, binding.TmdbType)
				}
				return binding
			}
		}
	}
	if hadSuccessResponse && cacheKey != "" {
		s.setResolvedTmdbCache(ctx, cacheKey, "", "")
	}
	return binding
}

type resolvedTmdbCacheEntry struct {
	TmdbId   string `json:"tmdbId"`
	TmdbType string `json:"tmdbType"`
}

func (s *sCatalogMetadataUsecase) getResolvedTmdbCache(ctx context.Context, cacheKey string) (resolvedTmdbCacheEntry, bool) {
	value, err := g.Redis().Do(ctx, "GET", cacheKey)
	if err != nil || value.IsNil() {
		return resolvedTmdbCacheEntry{}, false
	}
	var entry resolvedTmdbCacheEntry
	if json.Unmarshal(value.Bytes(), &entry) != nil {
		return resolvedTmdbCacheEntry{}, false
	}
	return entry, true
}

func (s *sCatalogMetadataUsecase) setResolvedTmdbCache(ctx context.Context, cacheKey string, tmdbId string, tmdbType string) {
	payload, err := json.Marshal(resolvedTmdbCacheEntry{
		TmdbId:   tmdbId,
		TmdbType: tmdbType,
	})
	if err != nil {
		return
	}
	ttl := time.Hour
	if tmdbId != "" {
		ttl = s.metadataCacheTtl(ctx, "catalog.metadata.tmdb.cacheTtl", 7*24*time.Hour)
	}
	_, _ = g.Redis().Do(ctx, "SET", cacheKey, payload, "EX", int(ttl.Seconds()))
}

func pickBestTmdbMatchForDouban(candidates []libmetadata.Item, douban *catalogout.TorrentMetadataItem) *libmetadata.Item {
	if len(candidates) == 0 || douban == nil {
		return nil
	}
	doubanTitle := strings.ToLower(strings.TrimSpace(douban.Title))
	doubanOrig := strings.ToLower(strings.TrimSpace(douban.OriginalTitle))
	doubanYear := strings.TrimSpace(douban.Year)

	titleMatches := func(c libmetadata.Item) bool {
		ct := strings.ToLower(strings.TrimSpace(c.Title))
		co := strings.ToLower(strings.TrimSpace(c.OriginalTitle))
		if doubanTitle != "" && (ct == doubanTitle || co == doubanTitle) {
			return true
		}
		if doubanOrig != "" && (ct == doubanOrig || co == doubanOrig) {
			return true
		}
		return false
	}

	// 1. 优先：片名完全一致 + 年份一致
	if doubanYear != "" {
		for i := range candidates {
			if candidates[i].Year == doubanYear && titleMatches(candidates[i]) {
				return &candidates[i]
			}
		}
		// 2. 次选：年份完全一致的首个结果（豆瓣与 TMDB 中文译名偶尔略有差异，如纪录片/副标题）
		for i := range candidates {
			if candidates[i].Year == doubanYear {
				return &candidates[i]
			}
		}
	}

	// 3. 兜底：无年份时仅接受片名完全一致
	for i := range candidates {
		if titleMatches(candidates[i]) {
			return &candidates[i]
		}
	}
	return nil
}
