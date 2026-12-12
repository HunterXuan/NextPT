// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"server/internal/model"
	"server/internal/model/entity"
	"server/internal/model/in/catalogin"
	"server/internal/model/out/catalogout"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/os/gtime"
)

type (
	ICatalogCategoryDomain interface {
		ListCategories(ctx context.Context) ([]entity.CatalogCategory, error)
		GetCategoryById(ctx context.Context, id uint) (*entity.CatalogCategory, error)
		AdminGetCategoryById(ctx context.Context, id uint) (*entity.CatalogCategory, error)
		AdminCreateCategory(ctx context.Context, nameI18N []byte, slug string, sortOrder int, enabled bool, uploadConfig []byte) (uint, error)
		AdminUpdateCategory(ctx context.Context, id uint, nameI18N []byte, slug *string, sortOrder *int, enabled *bool, uploadConfig *[]byte) error
		AdminDeleteCategory(ctx context.Context, id uint) error
		AdminListCategories(ctx context.Context) ([]entity.CatalogCategory, error)
	}
	ICatalogCategoryUsecase interface {
		ListCategories(ctx context.Context, actor *model.Actor, in catalogin.CategoryListInp) (*catalogout.CategoryListOut, error)
	}
	ICatalogCommentDomain interface {
		CreateComment(ctx context.Context, targetType string, targetId uint64, userId uint64, content string) (uint64, error)
		GetCommentById(ctx context.Context, id uint64) (*entity.CatalogComment, error)
		GetCommentsByIds(ctx context.Context, ids []uint64) ([]entity.CatalogComment, error)
		QueryCommentsByTarget(ctx context.Context, targetType string, targetId uint64, page int, size int) ([]entity.CatalogComment, int, error)
		ToggleLike(ctx context.Context, userId uint64, commentId uint64) (bool, error)
		GetCommentLikesByUser(ctx context.Context, userId uint64, commentIds []uint64) ([]entity.CatalogCommentLike, error)
		IncrementCommentRewardStats(ctx context.Context, commentId uint64) error
		QueryCommentIdsByTarget(ctx context.Context, targetType string, targetId uint64) ([]uint64, error)
		DeleteCommentsByTarget(ctx context.Context, targetType string, targetId uint64) error
	}
	ICatalogCommentUsecase interface {
		Create(ctx context.Context, actor *model.Actor, in catalogin.CommentCreateInp) (*catalogout.CommentCreateOut, error)
		CreateForRequest(ctx context.Context, actor *model.Actor, in catalogin.RequestCommentCreateInp) (*catalogout.CommentCreateOut, error)
		List(ctx context.Context, actor *model.Actor, in catalogin.CommentListInp) (*catalogout.CommentListOut, error)
		ListForRequest(ctx context.Context, actor *model.Actor, in catalogin.RequestCommentListInp) (*catalogout.CommentListOut, error)
		ToggleLike(ctx context.Context, actor *model.Actor, in catalogin.CommentToggleLikeInp) (*catalogout.CommentToggleLikeOut, error)
		ToggleLikeForRequest(ctx context.Context, actor *model.Actor, in catalogin.RequestCommentActionInp) (*catalogout.CommentToggleLikeOut, error)
		Reward(ctx context.Context, actor *model.Actor, in catalogin.CommentRewardInp) error
		RewardForRequest(ctx context.Context, actor *model.Actor, in catalogin.RequestCommentRewardInp) error
		Report(ctx context.Context, actor *model.Actor, in catalogin.CommentReportInp) error
		ReportForRequest(ctx context.Context, actor *model.Actor, in catalogin.RequestCommentReportInp) error
	}
	ICatalogMetadataDomain interface {
		GetTorrentMeta(ctx context.Context, torrentId uint64) (*entity.CatalogTorrentMeta, error)
		ListTorrentMetaByTorrentIds(ctx context.Context, torrentIds []uint64) (map[uint64]entity.CatalogTorrentMeta, error)
		// FindRelatedTorrentIds 按外部元数据标识（优先 TMDB -> IMDb -> Douban -> Bangumi）查找同作品的其它种子 ID
		FindRelatedTorrentIds(ctx context.Context, meta *entity.CatalogTorrentMeta, excludeTorrentId uint64, maxCandidates int) ([]uint64, error)
		UpdateTorrentMediaCache(ctx context.Context, torrentId uint64, posterUrl string, backdropUrl string) error
		UpsertTorrentBinding(ctx context.Context, torrentId uint64, binding model.CatalogTorrentMetadataBinding) error
		UpdateTmdbRating(ctx context.Context, tmdbId string, tmdbType string, rating float64) error
		UpdateImdbRating(ctx context.Context, imdbId string, rating float64) error
		UpdateDoubanRating(ctx context.Context, doubanId string, rating float64) error
		UpdateBangumiRating(ctx context.Context, bangumiId string, rating float64) error
		// ListTmdbMetaCandidates 单表查询已绑定 TMDB 的元数据记录（按 torrent_id 倒序），不做 JOIN
		ListTmdbMetaCandidates(ctx context.Context, limit int) ([]entity.CatalogTorrentMeta, error)
	}
	ICatalogMetadataUsecase interface {
		Search(ctx context.Context, actor *model.Actor, in catalogin.TorrentMetadataSearchInp) (*catalogout.TorrentMetadataSearchOut, error)
		GetTorrentMetadata(ctx context.Context, torrentId uint64) (*catalogout.TorrentMetadataOut, error)
		GetCachedTorrentMediaMap(ctx context.Context, torrentIds []uint64) map[uint64]model.CatalogTorrentMediaSummary
		ResolveBinding(ctx context.Context, binding model.CatalogTorrentMetadataBinding) (model.CatalogTorrentMetadataBinding, error)
		// Resolve 根据豆瓣 ID 或 IMDb ID 自动匹配对应的 TMDB 元数据（用于上传/编辑种子页一键关联）
		Resolve(ctx context.Context, actor *model.Actor, in catalogin.TorrentMetadataResolveInp) (*catalogout.TorrentMetadataResolveOut, error)
	}
	ICatalogRequestDomain interface {
		InsertRequest(ctx context.Context, request entity.CatalogRequest) (uint64, error)
		GetRequestById(ctx context.Context, id uint64) (*entity.CatalogRequest, error)
		GetRequestByIdForUpdate(ctx context.Context, id uint64) (*entity.CatalogRequest, error)
		QueryRequests(ctx context.Context, options model.CatalogRequestListOptions) ([]entity.CatalogRequest, int, error)
		HasActiveReseedRequest(ctx context.Context, torrentId uint64) (bool, error)
		ClaimRequest(ctx context.Context, id uint64, userId uint64, claimedAt *gtime.Time, expiresAt *gtime.Time) (bool, error)
		AbandonRequest(ctx context.Context, id uint64, userId uint64) (bool, error)
		SubmitRequest(ctx context.Context, id uint64, userId uint64, resultTorrentId uint64, submittedAt *gtime.Time) (bool, error)
		CompleteRequest(ctx context.Context, id uint64, completedAt *gtime.Time) (bool, error)
		CancelRequest(ctx context.Context, id uint64, cancelledBy uint64, reason string, cancelledAt *gtime.Time) (bool, error)
		QueryExpiredClaims(ctx context.Context, now *gtime.Time, limit int) ([]entity.CatalogRequest, error)
		ReleaseExpiredClaim(ctx context.Context, id uint64, claimedBy uint64, now *gtime.Time) (bool, error)
	}
	ICatalogRequestUsecase interface {
		List(ctx context.Context, actor *model.Actor, in catalogin.RequestListInp) (*catalogout.RequestListOut, error)
		Get(ctx context.Context, actor *model.Actor, in catalogin.RequestGetInp) (*catalogout.RequestDetailOut, error)
		Create(ctx context.Context, actor *model.Actor, in catalogin.RequestCreateInp) (*catalogout.RequestCreateOut, error)
		Claim(ctx context.Context, actor *model.Actor, in catalogin.RequestClaimInp) error
		Abandon(ctx context.Context, actor *model.Actor, in catalogin.RequestAbandonInp) error
		Submit(ctx context.Context, actor *model.Actor, in catalogin.RequestSubmitInp) error
		Complete(ctx context.Context, actor *model.Actor, in catalogin.RequestCompleteInp) error
		CompleteByAdmin(ctx context.Context, actor *model.Actor, in catalogin.RequestCompleteInp) error
		Cancel(ctx context.Context, actor *model.Actor, in catalogin.RequestCancelInp) error
		CancelByAdmin(ctx context.Context, actor *model.Actor, in catalogin.RequestCancelInp) error
		ReleaseExpiredClaims(ctx context.Context, limit int) (int, error)
	}
	ICatalogSubtitleDomain interface {
		InsertSubtitle(ctx context.Context, torrentId uint64, userId uint64, fileName string, ext string, size int, language string, anonymous bool) (uint64, error)
		UpdateSubtitleStoragePath(ctx context.Context, id uint64, path string) error
		GetSubtitleById(ctx context.Context, id uint64) (*entity.CatalogSubtitle, error)
		GetSubtitlesByIds(ctx context.Context, ids []uint64) ([]entity.CatalogSubtitle, error)
		IncrementDownloadCount(ctx context.Context, id uint64) error
		QuerySubtitles(ctx context.Context, torrentId uint64, page int, size int) ([]entity.CatalogSubtitle, int, error)
		UpdateSubtitle(ctx context.Context, id uint64, language string, userId uint64, isAdmin bool) error
		GetSubtitlesByTorrentId(ctx context.Context, torrentId uint64) ([]*entity.CatalogSubtitle, error)
		DeleteSubtitlesByTorrentId(ctx context.Context, torrentId uint64) error
		DeleteSubtitle(ctx context.Context, id uint64) error
	}
	ICatalogSubtitleUsecase interface {
		List(ctx context.Context, actor *model.Actor, in catalogin.SubtitleListInp) (*catalogout.SubtitleListOut, error)
		ListByTorrent(ctx context.Context, actor *model.Actor, in catalogin.TorrentSubtitleListInp) (*catalogout.SubtitleListOut, error)
		Upload(ctx context.Context, actor *model.Actor, in catalogin.SubtitleUploadInp) (uint64, error)
		Download(ctx context.Context, actor *model.Actor, in catalogin.SubtitleDownloadInp) (*catalogout.SubtitleDownloadOut, error)
		Update(ctx context.Context, actor *model.Actor, in catalogin.SubtitleUpdateInp) error
		Report(ctx context.Context, actor *model.Actor, in catalogin.SubtitleReportInp) error
	}
	ICatalogTagDomain interface {
		ListTagGroups(ctx context.Context) ([]entity.CatalogTagGroup, []entity.CatalogTag, error)
		GetTagsByIds(ctx context.Context, ids []uint) ([]entity.CatalogTag, error)
		ReplaceTorrentTags(ctx context.Context, torrentId uint64, tagIds []uint) error
		QueryTorrentTagsByTorrentIds(ctx context.Context, torrentIds []uint64) ([]entity.CatalogTorrentTag, []entity.CatalogTag, error)
		AdminGetTagGroupById(ctx context.Context, id uint) (*entity.CatalogTagGroup, error)
		AdminGetTagById(ctx context.Context, id uint) (*entity.CatalogTag, error)
		AdminCreateTagGroup(ctx context.Context, nameI18N []byte, slug string, categoryIds []byte, sortOrder int) (uint, error)
		AdminUpdateTagGroup(ctx context.Context, id uint, nameI18N []byte, categoryIds []byte, sortOrder int) error
		AdminDeleteTagGroup(ctx context.Context, id uint) error
		AdminCreateTag(ctx context.Context, groupId uint, nameI18N []byte, value string, sortOrder int) (uint, error)
		AdminUpdateTag(ctx context.Context, id uint, nameI18N []byte, sortOrder int) error
		AdminDeleteTag(ctx context.Context, id uint) error
		CountTagsByGroup(ctx context.Context, groupId uint) (int, error)
		CountTorrentTagsByTag(ctx context.Context, tagId uint) (int, error)
	}
	ICatalogTagUsecase interface {
		ListTagGroups(ctx context.Context, actor *model.Actor, in catalogin.TagGroupListInp) (*catalogout.TagGroupListOut, error)
	}
	ICatalogTorrentDomain interface {
		GetTorrentById(ctx context.Context, id uint64) (*entity.CatalogTorrent, error)
		GetTorrentByIdForUpdate(ctx context.Context, id uint64) (*entity.CatalogTorrent, error)
		GetTorrentByInfoHash(ctx context.Context, infoHash string) (*entity.CatalogTorrent, error)
		ResolveEffectiveTorrentPromotion(ctx context.Context, torrent *entity.CatalogTorrent, now *gtime.Time) model.CatalogTorrentPromotion
		PickNewTorrentPromotion(ctx context.Context, size uint64, now *gtime.Time) model.CatalogTorrentPromotion
		CalculatePromotedTorrentTraffic(ctx context.Context, torrent *entity.CatalogTorrent, rawUploaded int64, rawDownloaded int64, now *gtime.Time) (int64, int64)
		CheckCategoryExists(ctx context.Context, categoryId uint) error
		CountTorrentsByCategory(ctx context.Context, categoryId uint) (int, error)
		CheckInfoHashExists(ctx context.Context, infoHashBytes []byte) error
		SaveTorrent(ctx context.Context, torrentInsert *entity.CatalogTorrent, filesToInsert []entity.CatalogTorrentFile) (uint64, error)
		Bookmark(ctx context.Context, userId uint64, torrentId uint64) error
		Unbookmark(ctx context.Context, userId uint64, torrentId uint64) error
		QueryBookmarkedTorrents(ctx context.Context, actor *model.Actor, page int, size int) ([]entity.CatalogTorrent, int, error)
		ToggleLike(ctx context.Context, torrentId uint64, userId uint64) (bool, error)
		QueryTorrentLikes(ctx context.Context, torrentId uint64, page int, size int) ([]entity.CatalogTorrentLike, int, error)
		UpdateTorrent(ctx context.Context, id uint64, data model.CatalogTorrentUpdate) error
		AdminQueryReviewTorrents(ctx context.Context, options model.CatalogTorrentReviewListOptions) ([]entity.CatalogTorrent, int, error)
		QueryUserTorrents(ctx context.Context, userId uint64, options model.CatalogUserTorrentListOptions) ([]entity.CatalogTorrent, int, error)
		AdminApproveTorrent(ctx context.Context, id uint64, reviewedBy uint64, comment string, publishedAt *gtime.Time, spState int, spExpireAt *gtime.Time) (bool, error)
		AdminRejectTorrent(ctx context.Context, id uint64, reviewedBy uint64, comment string, reviewedAt *gtime.Time) (bool, error)
		ResubmitTorrent(ctx context.Context, id uint64, status int, submittedAt *gtime.Time, publishedAt *gtime.Time, spState int, spExpireAt *gtime.Time) (bool, error)
		AdminSetTorrentPinned(ctx context.Context, id uint64, pinned bool, pinWeight int) error
		AdminSetTorrentFeatured(ctx context.Context, id uint64, featured bool) error
		AdminSetTorrentPromotion(ctx context.Context, id uint64, spState int, spExpireAt *gtime.Time) error
		GetTorrentFiles(ctx context.Context, torrentId uint64) ([]entity.CatalogTorrentFile, error)
		GetTorrentsByIds(ctx context.Context, ids []uint64) ([]*entity.CatalogTorrent, error)
		DeleteTorrent(ctx context.Context, id uint64) error
		UpdateTorrentRewardStats(ctx context.Context, torrentId uint64, amount float64) error
		CheckBookmarked(ctx context.Context, torrentId uint64, userId uint64) (bool, error)
		// GetUserBookmarkedTorrentMap 批量查询当前用户在指定种子集合中的收藏状态
		GetUserBookmarkedTorrentMap(ctx context.Context, userId uint64, torrentIds []uint64) (map[uint64]bool, error)
		// ListPublishedTorrentsByIds 按 ID 列表查询已发布且未封禁的种子，按做种数与发布时间倒序
		ListPublishedTorrentsByIds(ctx context.Context, torrentIds []uint64, limit int) ([]entity.CatalogTorrent, error)
		CheckLiked(ctx context.Context, torrentId uint64, userId uint64) (bool, error)
		UpdateTorrentPeerStats(ctx context.Context, torrentId uint64, seeders int, leechers int) error
		IncrementTorrentStats(ctx context.Context, torrentId uint64, field string, amount float64) error
		GetTorrentsByHashes(ctx context.Context, hashes []string) ([]entity.CatalogTorrent, error)
		QueryTorrents(ctx context.Context, actor *model.Actor, options model.CatalogTorrentListOptions) ([]entity.CatalogTorrent, int, error)
		QueryRssTorrents(ctx context.Context, actor *model.Actor, options model.CatalogTorrentListOptions) ([]entity.CatalogTorrent, error)
		QueryHotVisibleTorrents(ctx context.Context, size int) ([]entity.CatalogTorrent, error)
		CheckTorrentBookmarked(ctx context.Context, torrentId uint64, userId uint64) (bool, error)
		CheckTorrentLiked(ctx context.Context, torrentId uint64, userId uint64) (bool, error)
		IncrementTorrentRewardStats(ctx context.Context, torrentId uint64, amount float64) error
		QueryActiveTorrentIds(ctx context.Context) ([]entity.CatalogTorrent, error)
		ApplyTorrentPublishedScope(m *gdb.Model) *gdb.Model
		CheckTorrentViewPolicy(ctx context.Context, actor *model.Actor, torrent *entity.CatalogTorrent) error
		CheckTorrentDownloadPolicy(ctx context.Context, actor *model.Actor, torrent *entity.CatalogTorrent) error
		CheckTorrentAnnouncePolicy(ctx context.Context, actor *model.Actor, torrent *entity.CatalogTorrent) error
		LoadViewableTorrent(ctx context.Context, actor *model.Actor, id uint64) (*entity.CatalogTorrent, error)
	}
	ICatalogTorrentUsecase interface {
		// List 获取种子分页列表
		List(ctx context.Context, actor *model.Actor, in catalogin.TorrentListInp) (*catalogout.TorrentListOut, error)
		ListMine(ctx context.Context, actor *model.Actor, in catalogin.TorrentGetMineInp) (*catalogout.TorrentMineListOut, error)
		ListRss(ctx context.Context, actor *model.Actor, in catalogin.TorrentRssInp) (*catalogout.TorrentRssOut, error)
		ListHot(ctx context.Context, actor *model.Actor, size int) (*catalogout.TorrentHotListOut, error)
		// Download 获取用户专属的种子文件内容
		Download(ctx context.Context, actor *model.Actor, in catalogin.TorrentDownloadInp) (*catalogout.TorrentDownloadOut, error)
		// Upload 解析用户上传的种子文件，处理为私有种子，并保存到数据库和 S3
		Upload(ctx context.Context, actor *model.Actor, in catalogin.TorrentUploadInp) (*catalogout.TorrentUploadOut, error)
		// HardDeleteTorrent 执行大统一的种子硬删除，包含所有关联业务数据和 S3 文件
		HardDeleteTorrent(ctx context.Context, torrentId uint64) error
		// Reward 赞赏种子
		Reward(ctx context.Context, actor *model.Actor, in catalogin.TorrentRewardInp) (*catalogout.TorrentRewardOut, error)
		// RewardList 获取种子赞赏列表
		RewardList(ctx context.Context, actor *model.Actor, in catalogin.TorrentRewardListInp) (*catalogout.TorrentRewardListOut, error)
		Bookmark(ctx context.Context, actor *model.Actor, in catalogin.TorrentBookmarkInp) error
		Unbookmark(ctx context.Context, actor *model.Actor, in catalogin.TorrentUnbookmarkInp) error
		ListBookmarkedTorrents(ctx context.Context, actor *model.Actor, in catalogin.TorrentBookmarkListInp) (*catalogout.TorrentBookmarkListOut, error)
		GetTorrent(ctx context.Context, actor *model.Actor, in catalogin.TorrentGetInp) (*catalogout.TorrentDetailOut, error)
		ListRelated(ctx context.Context, actor *model.Actor, in catalogin.TorrentRelatedListInp) (*catalogout.TorrentRelatedListOut, error)
		ToggleLike(ctx context.Context, actor *model.Actor, in catalogin.TorrentToggleLikeInp) (*catalogout.TorrentToggleLikeOut, error)
		ListLikes(ctx context.Context, actor *model.Actor, in catalogin.TorrentLikeListInp) (*catalogout.TorrentLikeListOut, error)
		Update(ctx context.Context, actor *model.Actor, in catalogin.TorrentUpdateInp) (*catalogout.TorrentUpdateOut, error)
		Resubmit(ctx context.Context, actor *model.Actor, in catalogin.TorrentResubmitInp) (*catalogout.TorrentResubmitOut, error)
		ListFiles(ctx context.Context, actor *model.Actor, in catalogin.TorrentFileListInp) (*catalogout.TorrentFileListOut, error)
		ListPeers(ctx context.Context, actor *model.Actor, in catalogin.TorrentPeerListInp) (*catalogout.TorrentPeerListOut, error)
		ListCompletions(ctx context.Context, actor *model.Actor, in catalogin.TorrentCompletionListInp) (*catalogout.TorrentCompletionListOut, error)
		Report(ctx context.Context, actor *model.Actor, in catalogin.TorrentReportInp) (*catalogout.TorrentReportOut, error)
	}
)

var (
	localCatalogCategoryDomain  ICatalogCategoryDomain
	localCatalogCategoryUsecase ICatalogCategoryUsecase
	localCatalogCommentDomain   ICatalogCommentDomain
	localCatalogCommentUsecase  ICatalogCommentUsecase
	localCatalogMetadataDomain  ICatalogMetadataDomain
	localCatalogMetadataUsecase ICatalogMetadataUsecase
	localCatalogRequestDomain   ICatalogRequestDomain
	localCatalogRequestUsecase  ICatalogRequestUsecase
	localCatalogSubtitleDomain  ICatalogSubtitleDomain
	localCatalogSubtitleUsecase ICatalogSubtitleUsecase
	localCatalogTagDomain       ICatalogTagDomain
	localCatalogTagUsecase      ICatalogTagUsecase
	localCatalogTorrentDomain   ICatalogTorrentDomain
	localCatalogTorrentUsecase  ICatalogTorrentUsecase
)

func CatalogCategoryDomain() ICatalogCategoryDomain {
	if localCatalogCategoryDomain == nil {
		panic("implement not found for interface ICatalogCategoryDomain, forgot register?")
	}
	return localCatalogCategoryDomain
}

func RegisterCatalogCategoryDomain(i ICatalogCategoryDomain) {
	localCatalogCategoryDomain = i
}

func CatalogCategoryUsecase() ICatalogCategoryUsecase {
	if localCatalogCategoryUsecase == nil {
		panic("implement not found for interface ICatalogCategoryUsecase, forgot register?")
	}
	return localCatalogCategoryUsecase
}

func RegisterCatalogCategoryUsecase(i ICatalogCategoryUsecase) {
	localCatalogCategoryUsecase = i
}

func CatalogCommentDomain() ICatalogCommentDomain {
	if localCatalogCommentDomain == nil {
		panic("implement not found for interface ICatalogCommentDomain, forgot register?")
	}
	return localCatalogCommentDomain
}

func RegisterCatalogCommentDomain(i ICatalogCommentDomain) {
	localCatalogCommentDomain = i
}

func CatalogCommentUsecase() ICatalogCommentUsecase {
	if localCatalogCommentUsecase == nil {
		panic("implement not found for interface ICatalogCommentUsecase, forgot register?")
	}
	return localCatalogCommentUsecase
}

func RegisterCatalogCommentUsecase(i ICatalogCommentUsecase) {
	localCatalogCommentUsecase = i
}

func CatalogMetadataDomain() ICatalogMetadataDomain {
	if localCatalogMetadataDomain == nil {
		panic("implement not found for interface ICatalogMetadataDomain, forgot register?")
	}
	return localCatalogMetadataDomain
}

func RegisterCatalogMetadataDomain(i ICatalogMetadataDomain) {
	localCatalogMetadataDomain = i
}

func CatalogMetadataUsecase() ICatalogMetadataUsecase {
	if localCatalogMetadataUsecase == nil {
		panic("implement not found for interface ICatalogMetadataUsecase, forgot register?")
	}
	return localCatalogMetadataUsecase
}

func RegisterCatalogMetadataUsecase(i ICatalogMetadataUsecase) {
	localCatalogMetadataUsecase = i
}

func CatalogRequestDomain() ICatalogRequestDomain {
	if localCatalogRequestDomain == nil {
		panic("implement not found for interface ICatalogRequestDomain, forgot register?")
	}
	return localCatalogRequestDomain
}

func RegisterCatalogRequestDomain(i ICatalogRequestDomain) {
	localCatalogRequestDomain = i
}

func CatalogRequestUsecase() ICatalogRequestUsecase {
	if localCatalogRequestUsecase == nil {
		panic("implement not found for interface ICatalogRequestUsecase, forgot register?")
	}
	return localCatalogRequestUsecase
}

func RegisterCatalogRequestUsecase(i ICatalogRequestUsecase) {
	localCatalogRequestUsecase = i
}

func CatalogSubtitleDomain() ICatalogSubtitleDomain {
	if localCatalogSubtitleDomain == nil {
		panic("implement not found for interface ICatalogSubtitleDomain, forgot register?")
	}
	return localCatalogSubtitleDomain
}

func RegisterCatalogSubtitleDomain(i ICatalogSubtitleDomain) {
	localCatalogSubtitleDomain = i
}

func CatalogSubtitleUsecase() ICatalogSubtitleUsecase {
	if localCatalogSubtitleUsecase == nil {
		panic("implement not found for interface ICatalogSubtitleUsecase, forgot register?")
	}
	return localCatalogSubtitleUsecase
}

func RegisterCatalogSubtitleUsecase(i ICatalogSubtitleUsecase) {
	localCatalogSubtitleUsecase = i
}

func CatalogTagDomain() ICatalogTagDomain {
	if localCatalogTagDomain == nil {
		panic("implement not found for interface ICatalogTagDomain, forgot register?")
	}
	return localCatalogTagDomain
}

func RegisterCatalogTagDomain(i ICatalogTagDomain) {
	localCatalogTagDomain = i
}

func CatalogTagUsecase() ICatalogTagUsecase {
	if localCatalogTagUsecase == nil {
		panic("implement not found for interface ICatalogTagUsecase, forgot register?")
	}
	return localCatalogTagUsecase
}

func RegisterCatalogTagUsecase(i ICatalogTagUsecase) {
	localCatalogTagUsecase = i
}

func CatalogTorrentDomain() ICatalogTorrentDomain {
	if localCatalogTorrentDomain == nil {
		panic("implement not found for interface ICatalogTorrentDomain, forgot register?")
	}
	return localCatalogTorrentDomain
}

func RegisterCatalogTorrentDomain(i ICatalogTorrentDomain) {
	localCatalogTorrentDomain = i
}

func CatalogTorrentUsecase() ICatalogTorrentUsecase {
	if localCatalogTorrentUsecase == nil {
		panic("implement not found for interface ICatalogTorrentUsecase, forgot register?")
	}
	return localCatalogTorrentUsecase
}

func RegisterCatalogTorrentUsecase(i ICatalogTorrentUsecase) {
	localCatalogTorrentUsecase = i
}
