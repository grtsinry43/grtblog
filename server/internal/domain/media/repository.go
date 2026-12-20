package media

import "context"

// ListFilter 控制上传文件列表的筛选与排序条件。
type ListFilter struct {
	Type      string // "", "picture", "file"
	Status    string // "", "all", "ready", "missing_thumbnail", "missing_file"
	MinSize   int64  // 字节下限，<=0 表示不筛选
	SortBy    string // "created_at" | "size"
	SortOrder string // "asc" | "desc"
}

// AffectedEntity 表示因 URL 替换受到影响的内容实体。
type AffectedEntity struct {
	ID       int64
	ShortURL string
}

// ReferenceReplaceResult 汇总一次 URL 引用替换的影响范围。
type ReferenceReplaceResult struct {
	Articles        []AffectedEntity
	Moments         []AffectedEntity
	Pages           []AffectedEntity
	Albums          []AffectedEntity
	ThinkingCount   int64
	PhotoCount      int64
	UserCount       int64
	SysConfigCount  int64
	FriendLinkCount int64
	TotalUpdated    int64
}

// ReferenceReplacer 负责在文件路径变化时同步替换数据库中的引用链接。
type ReferenceReplacer interface {
	ReplaceURLReferences(ctx context.Context, oldPublicURL string, newPublicURL string) (*ReferenceReplaceResult, error)
}

// OrphanScanner 提取全站业务表中引用到的 /uploads/... 路径集合（用于孤儿图片差集扫描）。
type OrphanScanner interface {
	CollectReferencedUploadPaths(ctx context.Context) ([]string, error)
}

// ContentExtInfoRecord 描述需要进行图片元信息查漏补缺的内容实体（文章/手记/页面）。
type ContentExtInfoRecord struct {
	Kind       string // "article" | "moment" | "page"
	ID         int64
	Title      string
	ShortURL   string
	Content    string
	ExtraImage string // article.cover 或 moment.img
	ExtInfo    []byte
}

// ContentExtInfoStore 负责批量读取与回写文章/手记/页面的 ext_info。
type ContentExtInfoStore interface {
	ListContentExtInfoRecords(ctx context.Context) ([]ContentExtInfoRecord, error)
	UpdateContentExtInfo(ctx context.Context, kind string, id int64, extInfo []byte) error
}

// Repository 定义上传文件的持久化操作。
type Repository interface {
	FindByHash(ctx context.Context, hash string) (*UploadFile, error)
	FindByID(ctx context.Context, id int64) (*UploadFile, error)
	Create(ctx context.Context, file *UploadFile) error
	Update(ctx context.Context, file *UploadFile) error
	UpdatePath(ctx context.Context, id int64, path string) error
	UpdateName(ctx context.Context, id int64, name string) error
	List(ctx context.Context, offset int, limit int) ([]UploadFile, int64, error)
	ListWithFilter(ctx context.Context, filter ListFilter, offset int, limit int) ([]UploadFile, int64, error)
	ListAll(ctx context.Context) ([]UploadFile, error)
	DeleteByID(ctx context.Context, id int64) error
}
