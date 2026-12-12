package catalog

import (
	"context"
	"strings"

	"server/internal/dao"
	"server/internal/model"
	"server/internal/model/entity"
	"server/internal/service"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/frame/g"
)

type sCatalogMetadataDomain struct{}

func init() {
	service.RegisterCatalogMetadataDomain(NewCatalogMetadataDomain())
}

func NewCatalogMetadataDomain() *sCatalogMetadataDomain {
	return &sCatalogMetadataDomain{}
}

func (s *sCatalogMetadataDomain) GetTorrentMeta(ctx context.Context, torrentId uint64) (*entity.CatalogTorrentMeta, error) {
	var meta entity.CatalogTorrentMeta
	err := dao.CatalogTorrentMeta.Ctx(ctx).
		Where(dao.CatalogTorrentMeta.Columns().TorrentId, torrentId).
		Scan(&meta)
	if err != nil {
		return nil, err
	}
	if meta.Id == 0 {
		return nil, nil
	}
	return &meta, nil
}

func (s *sCatalogMetadataDomain) ListTorrentMetaByTorrentIds(ctx context.Context, torrentIds []uint64) (map[uint64]entity.CatalogTorrentMeta, error) {
	result := make(map[uint64]entity.CatalogTorrentMeta, len(torrentIds))
	if len(torrentIds) == 0 {
		return result, nil
	}
	var list []entity.CatalogTorrentMeta
	err := dao.CatalogTorrentMeta.Ctx(ctx).
		WhereIn(dao.CatalogTorrentMeta.Columns().TorrentId, torrentIds).
		Scan(&list)
	if err != nil {
		return nil, err
	}
	for _, item := range list {
		result[item.TorrentId] = item
	}
	return result, nil
}

// FindRelatedTorrentIds 按外部元数据标识（优先 TMDB -> IMDb -> Douban -> Bangumi）查找同作品的其它种子 ID
func (s *sCatalogMetadataDomain) FindRelatedTorrentIds(ctx context.Context, meta *entity.CatalogTorrentMeta, excludeTorrentId uint64, maxCandidates int) ([]uint64, error) {
	if meta == nil {
		return nil, nil
	}
	if maxCandidates <= 0 {
		maxCandidates = 36
	}
	cols := dao.CatalogTorrentMeta.Columns()
	m := dao.CatalogTorrentMeta.Ctx(ctx).
		Fields(cols.TorrentId).
		WhereNot(cols.TorrentId, excludeTorrentId)

	tmdbId := strings.TrimSpace(meta.TmdbId)
	tmdbType := strings.TrimSpace(meta.TmdbType)
	imdbId := strings.TrimSpace(meta.ImdbId)
	doubanId := strings.TrimSpace(meta.DoubanId)
	bangumiId := strings.TrimSpace(meta.BangumiId)

	switch {
	case tmdbId != "" && tmdbType != "":
		m = m.Where(cols.TmdbId, tmdbId).Where(cols.TmdbType, tmdbType)
	case imdbId != "":
		m = m.Where(cols.ImdbId, imdbId)
	case doubanId != "":
		m = m.Where(cols.DoubanId, doubanId)
	case bangumiId != "":
		m = m.Where(cols.BangumiId, bangumiId)
	default:
		return nil, nil
	}

	var rows []struct {
		TorrentId uint64 `orm:"torrent_id"`
	}
	if err := m.Limit(maxCandidates).Scan(&rows); err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		if r.TorrentId > 0 && r.TorrentId != excludeTorrentId {
			ids = append(ids, r.TorrentId)
		}
	}
	return ids, nil
}

func (s *sCatalogMetadataDomain) UpdateTorrentMediaCache(ctx context.Context, torrentId uint64, posterUrl string, backdropUrl string) error {
	if torrentId == 0 {
		return nil
	}
	meta, err := s.GetTorrentMeta(ctx, torrentId)
	if err != nil || meta == nil {
		return err
	}
	extra := map[string]any{}
	if meta.Extra != nil && !meta.Extra.IsNil() {
		_ = meta.Extra.Scan(&extra)
	}
	extra["posterUrl"] = strings.TrimSpace(posterUrl)
	extra["backdropUrl"] = strings.TrimSpace(backdropUrl)
	columns := dao.CatalogTorrentMeta.Columns()
	_, err = dao.CatalogTorrentMeta.Ctx(ctx).
		Where(columns.TorrentId, torrentId).
		Data(columns.Extra, gjson.MustEncodeString(extra)).
		Update()
	return err
}

func (s *sCatalogMetadataDomain) UpsertTorrentBinding(ctx context.Context, torrentId uint64, binding model.CatalogTorrentMetadataBinding) error {
	binding = binding.Normalized()
	meta, err := s.GetTorrentMeta(ctx, torrentId)
	if err != nil {
		return err
	}

	columns := dao.CatalogTorrentMeta.Columns()
	data := g.Map{
		columns.TorrentId: torrentId,
		columns.ImdbId:    binding.ImdbId,
		columns.DoubanId:  binding.DoubanId,
		columns.BangumiId: binding.BangumiId,
		columns.TmdbId:    binding.TmdbId,
		columns.TmdbType:  binding.TmdbType,
	}
	if meta != nil {
		bindingChanged := false
		if meta.ImdbId != binding.ImdbId {
			data[columns.ImdbRating] = nil
			bindingChanged = true
		}
		if meta.DoubanId != binding.DoubanId {
			data[columns.DoubanRating] = nil
			bindingChanged = true
		}
		if meta.BangumiId != binding.BangumiId {
			data[columns.BangumiRating] = nil
			bindingChanged = true
		}
		if meta.TmdbId != binding.TmdbId || meta.TmdbType != binding.TmdbType {
			data[columns.TmdbRating] = nil
			bindingChanged = true
		}
		if bindingChanged {
			data[columns.Extra] = nil
		}
	}

	_, err = dao.CatalogTorrentMeta.Ctx(ctx).Data(data).Save()
	return err
}

func (s *sCatalogMetadataDomain) UpdateTmdbRating(ctx context.Context, tmdbId string, tmdbType string, rating float64) error {
	if tmdbId == "" || tmdbType == "" {
		return nil
	}
	columns := dao.CatalogTorrentMeta.Columns()
	_, err := dao.CatalogTorrentMeta.Ctx(ctx).
		Where(columns.TmdbId, tmdbId).
		Where(columns.TmdbType, tmdbType).
		Data(columns.TmdbRating, rating).
		Update()
	return err
}

func (s *sCatalogMetadataDomain) UpdateImdbRating(ctx context.Context, imdbId string, rating float64) error {
	if imdbId == "" {
		return nil
	}
	columns := dao.CatalogTorrentMeta.Columns()
	_, err := dao.CatalogTorrentMeta.Ctx(ctx).
		Where(columns.ImdbId, imdbId).
		Data(columns.ImdbRating, rating).
		Update()
	return err
}

func (s *sCatalogMetadataDomain) UpdateDoubanRating(ctx context.Context, doubanId string, rating float64) error {
	if doubanId == "" {
		return nil
	}
	columns := dao.CatalogTorrentMeta.Columns()
	_, err := dao.CatalogTorrentMeta.Ctx(ctx).
		Where(columns.DoubanId, doubanId).
		Data(columns.DoubanRating, rating).
		Update()
	return err
}

func (s *sCatalogMetadataDomain) UpdateBangumiRating(ctx context.Context, bangumiId string, rating float64) error {
	if bangumiId == "" {
		return nil
	}
	columns := dao.CatalogTorrentMeta.Columns()
	_, err := dao.CatalogTorrentMeta.Ctx(ctx).
		Where(columns.BangumiId, bangumiId).
		Data(columns.BangumiRating, rating).
		Update()
	return err
}

// ListTmdbMetaCandidates 单表查询已绑定 TMDB 的元数据记录（按 torrent_id 倒序），不做 JOIN
func (s *sCatalogMetadataDomain) ListTmdbMetaCandidates(ctx context.Context, limit int) ([]entity.CatalogTorrentMeta, error) {
	if limit <= 0 {
		limit = 500
	}
	cols := dao.CatalogTorrentMeta.Columns()
	var rows []entity.CatalogTorrentMeta
	err := dao.CatalogTorrentMeta.Ctx(ctx).
		Fields(cols.TorrentId, cols.TmdbId, cols.TmdbType).
		Where(cols.TmdbId+" != ?", "").
		OrderDesc(cols.TorrentId).
		Limit(limit).
		Scan(&rows)
	if err != nil {
		return nil, err
	}
	return rows, nil
}
