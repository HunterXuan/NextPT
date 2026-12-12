package economy

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"

	"server/internal/consts"
	"server/internal/model/entity"
	"server/internal/model/out/catalogout"
	"server/internal/model/out/economyout"
	"server/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/os/gcache"
)

const (
	dailyCheckinDateLayout = "2006-01-02"
	dailyPickPoolMemTTL    = 2 * time.Hour
	dailyPickMetaScanLimit = 500
	dailyPickPoolMaxWorks  = 200
)

type dailyCheckinConfig struct {
	Enabled       bool    `json:"enabled"`
	BaseBonus     float64 `json:"baseBonus"`
	LuckStep      float64 `json:"luckStep"`
	MaxDailyBonus float64 `json:"maxDailyBonus"`
}

type dailyPickCandidate struct {
	TmdbId          string
	TmdbType        string
	SampleTorrentId uint64
	TorrentCount    int
}

type sEconomyCheckinUsecase struct{}

func init() {
	service.RegisterEconomyCheckinUsecase(NewEconomyCheckinUsecase())
}

func NewEconomyCheckinUsecase() *sEconomyCheckinUsecase {
	return &sEconomyCheckinUsecase{}
}

func (s *sEconomyCheckinUsecase) GetStatus(ctx context.Context, userId uint64) (*economyout.DailyCheckinStatusOut, error) {
	cfg := s.loadConfig(ctx)
	now := time.Now()
	todayStr := now.Format(dailyCheckinDateLayout)

	if cached := s.getCachedDailyResult(ctx, todayStr, userId); cached != nil {
		cached.Enabled = cfg.Enabled
		return cached, nil
	}

	logs, err := service.EconomyBonusDomain().ListUserActionPeriods(ctx, userId, consts.EconomyBonusActionDailyCheckin, 366)
	if err != nil {
		return nil, err
	}
	totalDays, err := service.EconomyBonusDomain().CountUserActionLogs(ctx, userId, consts.EconomyBonusActionDailyCheckin)
	if err != nil {
		return nil, err
	}

	checkedIn, streakDays, todayReward := s.computeProgress(now, logs)
	out := &economyout.DailyCheckinStatusOut{
		Enabled:     cfg.Enabled,
		CheckedIn:   checkedIn,
		Date:        todayStr,
		StreakDays:  streakDays,
		TotalDays:   totalDays,
		TodayReward: todayReward,
	}

	if checkedIn {
		out.DailyPick = s.pickRandomWork(ctx)
		s.cacheDailyResult(ctx, now, todayStr, userId, out)
	}
	return out, nil
}

func (s *sEconomyCheckinUsecase) Checkin(ctx context.Context, userId uint64) (*economyout.DailyCheckinStatusOut, error) {
	cfg := s.loadConfig(ctx)
	if !cfg.Enabled {
		return nil, gerror.New(gi18n.T(ctx, "economy.checkin.disabled"))
	}

	now := time.Now()
	todayStr := now.Format(dailyCheckinDateLayout)

	if cached := s.getCachedDailyResult(ctx, todayStr, userId); cached != nil && cached.CheckedIn {
		return nil, gerror.New(gi18n.T(ctx, "economy.checkin.already_checked_in"))
	}

	logs, err := service.EconomyBonusDomain().ListUserActionPeriods(ctx, userId, consts.EconomyBonusActionDailyCheckin, 366)
	if err != nil {
		return nil, err
	}
	checkedIn, streakDays, _ := s.computeProgress(now, logs)
	if checkedIn {
		return nil, gerror.New(gi18n.T(ctx, "economy.checkin.already_checked_in"))
	}

	newStreak := streakDays + 1
	reward := s.rollReward(newStreak, cfg, rand.Float64)
	remark := fmt.Sprintf(gi18n.T(ctx, "economy.checkin.remark"), newStreak)

	if err := service.EconomyBonusUsecase().AddBonus(
		ctx, userId, reward, consts.EconomyBonusActionDailyCheckin, "", 0, remark, todayStr,
	); err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") || strings.Contains(err.Error(), "Error 1062") {
			return nil, gerror.New(gi18n.T(ctx, "economy.checkin.already_checked_in"))
		}
		return nil, err
	}

	var balanceAfterPtr *float64
	if balance, err := service.EconomyBonusDomain().GetUserBonus(ctx, userId); err == nil {
		balanceAfterPtr = &balance
	}

	totalDays, err := service.EconomyBonusDomain().CountUserActionLogs(ctx, userId, consts.EconomyBonusActionDailyCheckin)
	if err != nil {
		totalDays = newStreak
	}

	out := &economyout.DailyCheckinStatusOut{
		Enabled:     cfg.Enabled,
		CheckedIn:   true,
		Date:        todayStr,
		StreakDays:  newStreak,
		TotalDays:   totalDays,
		TodayReward: reward,
		DailyPick:   s.pickRandomWork(ctx),
	}
	s.cacheDailyResult(ctx, now, todayStr, userId, out)

	out.BalanceAfter = balanceAfterPtr
	return out, nil
}

func (s *sEconomyCheckinUsecase) loadConfig(ctx context.Context) dailyCheckinConfig {
	cfg := dailyCheckinConfig{
		Enabled:       true,
		BaseBonus:     10,
		LuckStep:      2,
		MaxDailyBonus: 30,
	}
	cacheKey := service.SysCache().KeySiteConfigFullPath(ctx, consts.SiteConfigEconomyDailyCheckin)
	val, err := gcache.GetOrSetFunc(ctx, cacheKey, func(ctx context.Context) (any, error) {
		return service.SiteConfigDomain().GetByPath(ctx, consts.SiteConfigEconomyDailyCheckin).Val(), nil
	}, 10*time.Minute)
	if err == nil && val != nil && !val.IsNil() {
		_ = val.Struct(&cfg)
	} else if v := service.SiteConfigDomain().GetByPath(ctx, consts.SiteConfigEconomyDailyCheckin); v != nil && !v.IsNil() {
		_ = v.Struct(&cfg)
	}

	cfg.BaseBonus = math.Max(0, cfg.BaseBonus)
	cfg.LuckStep = math.Max(0, cfg.LuckStep)
	if cfg.MaxDailyBonus < cfg.BaseBonus {
		cfg.MaxDailyBonus = cfg.BaseBonus
	}
	return cfg
}

func (s *sEconomyCheckinUsecase) getCachedDailyResult(ctx context.Context, todayStr string, userId uint64) *economyout.DailyCheckinStatusOut {
	val, err := g.Redis().Get(ctx, service.SysCache().KeyEconomyDailyCheckinResult(ctx, todayStr, userId))
	if err != nil || val.IsNil() || val.String() == "" {
		return nil
	}
	var out economyout.DailyCheckinStatusOut
	if json.Unmarshal(val.Bytes(), &out) != nil {
		return nil
	}
	return &out
}

func (s *sEconomyCheckinUsecase) cacheDailyResult(ctx context.Context, now time.Time, todayStr string, userId uint64, out *economyout.DailyCheckinStatusOut) {
	if out == nil || !out.CheckedIn {
		return
	}
	payload := *out
	payload.BalanceAfter = nil
	if raw, err := json.Marshal(payload); err == nil {
		_ = g.Redis().SetEX(ctx, service.SysCache().KeyEconomyDailyCheckinResult(ctx, todayStr, userId), string(raw), s.secondsUntilEndOfDay(now))
	}
}

func (s *sEconomyCheckinUsecase) secondsUntilEndOfDay(now time.Time) int64 {
	nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	if ttl := int64(nextMidnight.Sub(now).Seconds()); ttl >= 60 {
		return ttl
	}
	return 60
}

// loadCandidatePool 进程内加锁缓存（2 小时）站内 TMDB 作品轻量列表（仅 1 次单表查询，不触发外部元数据拉取）
func (s *sEconomyCheckinUsecase) loadCandidatePool(ctx context.Context) []dailyPickCandidate {
	cacheKey := service.SysCache().KeyEconomyDailyPickPool(ctx)
	val, err := gcache.GetOrSetFuncLock(ctx, cacheKey, func(ctx context.Context) (any, error) {
		pool := s.queryCandidatePool(ctx)
		if len(pool) == 0 {
			return nil, nil
		}
		return pool, nil
	}, dailyPickPoolMemTTL)
	if err != nil || val == nil || val.IsNil() {
		return nil
	}
	pool, _ := val.Val().([]dailyPickCandidate)
	return pool
}

func (s *sEconomyCheckinUsecase) queryCandidatePool(ctx context.Context) []dailyPickCandidate {
	metas, err := service.CatalogMetadataDomain().ListTmdbMetaCandidates(ctx, dailyPickMetaScanLimit)
	if err != nil || len(metas) == 0 {
		return nil
	}

	indexByWork := make(map[string]int, dailyPickPoolMaxWorks)
	pool := make([]dailyPickCandidate, 0, dailyPickPoolMaxWorks)
	for _, m := range metas {
		tmdbId := strings.TrimSpace(m.TmdbId)
		tmdbType := strings.TrimSpace(m.TmdbType)
		if m.TorrentId == 0 || tmdbId == "" {
			continue
		}
		key := tmdbType + ":" + tmdbId
		if idx, exists := indexByWork[key]; exists {
			pool[idx].TorrentCount++
			continue
		}
		if len(pool) >= dailyPickPoolMaxWorks {
			continue
		}
		indexByWork[key] = len(pool)
		pool = append(pool, dailyPickCandidate{
			TmdbId:          tmdbId,
			TmdbType:        tmdbType,
			SampleTorrentId: m.TorrentId,
			TorrentCount:    1,
		})
	}
	return pool
}

// pickRandomWork 从轻量候选池随机抽 1 部作品，只拉取这 1 部的元数据详情
func (s *sEconomyCheckinUsecase) pickRandomWork(ctx context.Context) *economyout.DailyCheckinPick {
	pool := s.loadCandidatePool(ctx)
	if len(pool) == 0 {
		return nil
	}
	work := pool[rand.IntN(len(pool))]
	meta, err := service.CatalogMetadataUsecase().GetTorrentMetadata(ctx, work.SampleTorrentId)
	if err != nil || meta == nil || meta.Data == nil {
		return nil
	}
	title := strings.TrimSpace(meta.Data.Title)
	if title == "" {
		return nil
	}
	tmdbType := work.TmdbType
	if tmdbType == "" {
		tmdbType = strings.TrimSpace(meta.Binding.TmdbType)
	}
	return &economyout.DailyCheckinPick{
		TmdbId:       work.TmdbId,
		TmdbType:     tmdbType,
		Title:        title,
		Year:         strings.TrimSpace(meta.Data.Year),
		Overview:     strings.TrimSpace(meta.Data.Overview),
		PosterUrl:    strings.TrimSpace(meta.Data.PosterUrl),
		Rating:       s.bestRating(meta),
		TorrentCount: work.TorrentCount,
	}
}

func (s *sEconomyCheckinUsecase) computeProgress(now time.Time, logs []entity.EconomyBonusLog) (checkedIn bool, streakDays int, todayReward float64) {
	todayStr := now.Format(dailyCheckinDateLayout)
	periodReward := make(map[string]float64, len(logs))
	for _, item := range logs {
		if p := strings.TrimSpace(item.Period); p != "" {
			if _, exists := periodReward[p]; !exists {
				periodReward[p] = item.Amount
			}
		}
	}

	if reward, ok := periodReward[todayStr]; ok {
		checkedIn = true
		todayReward = reward
	}

	cursor := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if !checkedIn {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for {
		if _, ok := periodReward[cursor.Format(dailyCheckinDateLayout)]; !ok {
			break
		}
		streakDays++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return checkedIn, streakDays, todayReward
}

// rollReward 基础点数 + [0, min(连签天数 * luckStep, 上限差值)] 随机取整，受 MaxDailyBonus 限制
func (s *sEconomyCheckinUsecase) rollReward(streakDays int, cfg dailyCheckinConfig, randFloat func() float64) float64 {
	if streakDays < 1 {
		streakDays = 1
	}
	base := math.Min(cfg.BaseBonus, cfg.MaxDailyBonus)
	luckCap := math.Floor(math.Min(float64(streakDays)*cfg.LuckStep, math.Max(0, cfg.MaxDailyBonus-base)))
	luck := 0.0
	if luckCap > 0 && randFloat != nil {
		r := math.Min(math.Max(randFloat(), 0), math.Nextafter(1, 0))
		luck = math.Floor(r * (luckCap + 1))
	}
	return math.Round(math.Min(base+luck, cfg.MaxDailyBonus)*100) / 100
}

func (s *sEconomyCheckinUsecase) bestRating(meta *catalogout.TorrentMetadataOut) float64 {
	if meta.Data != nil && meta.Data.Rating > 0 {
		return meta.Data.Rating
	}
	for _, src := range meta.Sources {
		if src.Rating > 0 {
			return src.Rating
		}
	}
	for _, r := range []float64{meta.Binding.TmdbRating, meta.Binding.DoubanRating, meta.Binding.ImdbRating, meta.Binding.BangumiRating} {
		if r > 0 {
			return r
		}
	}
	return 0
}
