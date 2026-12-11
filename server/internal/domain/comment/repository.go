package comment

import (
	"context"
	"time"
)

type PublicListOptions struct {
	AreaID          int64
	ViewerAuthorID  *int64
	ViewerVisitorID string
}

type AdminListOptions struct {
	AreaID       *int64
	Status       string
	OnlyUnviewed bool
	Page         int
	PageSize     int
}

type AdminVisitorListOptions struct {
	Keyword  string
	Page     int
	PageSize int
}

type BlockAndDeleteFilter struct {
	TargetID  int64
	AuthorID  *int64
	Email     *string
	VisitorID *string
	IP        *string
	Since     *time.Time
}

type BlockAndDeleteMatch struct {
	MatchedCount    int64
	DeletedCount    int64
	AffectedAreaIDs []int64
}

type CommentRepository interface {
	GetAreaByID(ctx context.Context, id int64) (*CommentArea, error)
	GetContentTitleByTypeAndID(ctx context.Context, areaType string, contentID int64) (string, error)
	GetContentViewPathByTypeAndID(ctx context.Context, areaType string, contentID int64) (string, error)
	SetAreaClosed(ctx context.Context, areaID int64, isClosed bool) error
	FindByID(ctx context.Context, id int64) (*Comment, error)
	FindByFederatedObjectID(ctx context.Context, objectID string) (*Comment, error)
	ListPublicRootsByAreaID(ctx context.Context, options PublicListOptions, page, pageSize int) ([]*Comment, int64, error)
	ListPublicRepliesByRootIDs(ctx context.Context, options PublicListOptions, rootIDs []int64) ([]*Comment, error)
	ListForAdmin(ctx context.Context, options AdminListOptions) ([]*Comment, int64, error)
	Create(ctx context.Context, comment *Comment) error
	Update(ctx context.Context, comment *Comment) error
	Delete(ctx context.Context, id int64) error
	SetViewedStatus(ctx context.Context, ids []int64, isViewed bool) error
	SetAllViewedStatus(ctx context.Context, isViewed bool) error
	SetAuthorStatus(ctx context.Context, id int64, isAuthor bool) error
	UpdateStatus(ctx context.Context, id int64, status string) error
	SetTopStatus(ctx context.Context, id int64, isTop bool) error
	ExistsBlockedIdentity(ctx context.Context, authorID *int64, email *string, visitorID *string) (bool, error)
	PreviewBlockAndDelete(ctx context.Context, filter BlockAndDeleteFilter) (*BlockAndDeleteMatch, error)
	BlockAndDelete(ctx context.Context, filter BlockAndDeleteFilter) (*BlockAndDeleteMatch, error)
	ListVisitors(ctx context.Context, options AdminVisitorListOptions) ([]VisitorProfile, int64, error)
	GetVisitorProfile(ctx context.Context, visitorID string, recentLimit int) (*VisitorProfile, []VisitorRecentComment, error)
	GetVisitorInsights(ctx context.Context, days int) (*VisitorInsights, error)
}
