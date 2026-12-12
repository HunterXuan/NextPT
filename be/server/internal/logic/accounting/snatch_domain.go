package accounting

import (
	"context"

	"server/internal/dao"
	"server/internal/model/do"
	"server/internal/model/entity"
	"server/internal/model/in/accountingin"
	"server/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

type sAccountingSnatchDomain struct{}

func init() {
	service.RegisterAccountingSnatchDomain(NewAccountingSnatchDomain())
}

func NewAccountingSnatchDomain() *sAccountingSnatchDomain {
	return &sAccountingSnatchDomain{}
}

func (s *sAccountingSnatchDomain) RecordSnatch(ctx context.Context, in accountingin.RecordSnatchInp) (bool, error) {
	seedTime := 0
	leechTime := 0
	if in.IsSeeder {
		seedTime = in.TimeDiff
	} else {
		leechTime = in.TimeDiff
	}

	if _, err := dao.TrackerSnatch.Ctx(ctx).InsertIgnore(do.TrackerSnatch{
		TorrentId: in.TorrentId,
		UserId:    in.UserId,
		StartedAt: in.EventTime,
	}); err != nil {
		return false, err
	}

	completedTransition := false
	if in.IsSeeder {
		completedFlag := 0
		if in.IsCompletedEvent {
			completedFlag = 1
		}
		// 1) 明确收到 BEP-3 event=completed 且 left=0；或
		// 2) event=completed 丢包兜底：之前在下载(remaining > 0)且确实产生过实际下载流量(downloaded + downloadedDiff > 0)
		res, err := g.DB().Exec(ctx, `
			UPDATE tracker_snatch SET completed_at = ?
			WHERE torrent_id = ? AND user_id = ? AND completed_at IS NULL
			  AND (? = 1 OR (remaining > 0 AND downloaded + ? > 0))
		`, in.EventTime, in.TorrentId, in.UserId, completedFlag, in.DownloadedDiff)
		if err != nil {
			return false, err
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return false, err
		}
		completedTransition = affected > 0
	}

	sql := `
		UPDATE tracker_snatch SET
			ipv4 = ?,
			ipv6 = ?,
			port = ?,
			uploaded = uploaded + ?,
			downloaded = downloaded + ?,
			remaining = ?,
			seed_time = seed_time + ?,
			leech_time = leech_time + ?,
			is_finished = IF(?, 1, is_finished),
			last_action = ?
		WHERE torrent_id = ? AND user_id = ?
	`

	_, err := g.DB().Exec(ctx, sql,
		in.Ipv4, in.Ipv6, in.Port,
		in.UploadedDiff, in.DownloadedDiff, in.Remaining,
		seedTime, leechTime, in.IsSeeder,
		in.EventTime,
		in.TorrentId, in.UserId,
	)
	if err != nil {
		return false, err
	}
	return completedTransition, nil
}

func (s *sAccountingSnatchDomain) ListCompletions(ctx context.Context, torrentId uint64, page, size int) ([]*entity.TrackerSnatch, int, error) {
	m := dao.TrackerSnatch.Ctx(ctx).
		Where(dao.TrackerSnatch.Columns().TorrentId, torrentId).
		WhereNotNull(dao.TrackerSnatch.Columns().CompletedAt)
	total, err := m.Count()
	if err != nil {
		return nil, 0, err
	}
	var list []*entity.TrackerSnatch
	err = m.Page(page, size).OrderDesc(dao.TrackerSnatch.Columns().CompletedAt).OrderDesc(dao.TrackerSnatch.Columns().Id).Scan(&list)
	return list, total, err
}

func (s *sAccountingSnatchDomain) ListSnatches(ctx context.Context, userId uint64, page, size int, isFinished *bool) ([]*entity.TrackerSnatch, int, error) {
	m := dao.TrackerSnatch.Ctx(ctx).Where("user_id", userId)
	if isFinished != nil {
		m = m.Where("is_finished", *isFinished)
	}

	total, err := m.Count()
	if err != nil {
		return nil, 0, err
	}

	var list []*entity.TrackerSnatch
	err = m.Page(page, size).OrderDesc("last_action").Scan(&list)
	return list, total, err
}

func (s *sAccountingSnatchDomain) GetSnatch(ctx context.Context, userId uint64, torrentId uint64) (*entity.TrackerSnatch, error) {
	var snatch *entity.TrackerSnatch
	err := dao.TrackerSnatch.Ctx(ctx).Where("user_id", userId).Where("torrent_id", torrentId).Scan(&snatch)
	return snatch, err
}

// ListUserSnatchStates 批量查询当前用户在指定种子集合中的历史下载/完成状态
func (s *sAccountingSnatchDomain) ListUserSnatchStates(ctx context.Context, userId uint64, torrentIds []uint64) (map[uint64]bool, error) {
	result := make(map[uint64]bool)
	if userId == 0 || len(torrentIds) == 0 {
		return result, nil
	}
	var rows []struct {
		TorrentId  uint64 `orm:"torrent_id"`
		IsFinished bool   `orm:"is_finished"`
	}
	cols := dao.TrackerSnatch.Columns()
	err := dao.TrackerSnatch.Ctx(ctx).
		Fields(cols.TorrentId, cols.IsFinished).
		Where(cols.UserId, userId).
		WhereIn(cols.TorrentId, torrentIds).
		Scan(&rows)
	if err != nil {
		return result, err
	}
	for _, r := range rows {
		result[r.TorrentId] = r.IsFinished
	}
	return result, nil
}

func (s *sAccountingSnatchDomain) DeleteSnatchesByTorrentId(ctx context.Context, torrentId uint64) error {
	_, err := dao.TrackerSnatch.Ctx(ctx).Where(dao.TrackerSnatch.Columns().TorrentId, torrentId).Delete()
	return err
}
