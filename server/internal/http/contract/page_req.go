package contract

import (
	"encoding/json"
	"strings"
	"time"
)

// CreatePageReq 创建页面请求。
type CreatePageReq struct {
	Title        string     `json:"title" validate:"required,max=255"`
	Description  *string    `json:"description,omitempty"`
	AISummary    *string    `json:"aiSummary,omitempty"`
	Content      string     `json:"content" validate:"required"`
	ShortURL     *string    `json:"shortUrl"`
	AllowComment *bool      `json:"allowComment,omitempty"`
	IsEnabled    bool       `json:"isEnabled"`
	IsBuiltin    bool       `json:"isBuiltin"`
	ExtInfo      *JSONRaw   `json:"extInfo,omitempty" swaggertype:"object"`
	Presentation *JSONRaw   `json:"presentation,omitempty" swaggertype:"object"`
	CreatedAt    *time.Time `json:"createdAt,omitempty"`
	Views        *int64     `json:"views,omitempty"` // 可选：自定义初始阅读量
}

type createPageReqJSON struct {
	Title        string   `json:"title"`
	Description  *string  `json:"description"`
	AISummary    *string  `json:"aiSummary"`
	Content      string   `json:"content"`
	ShortURL     *string  `json:"shortUrl"`
	AllowComment *bool    `json:"allowComment"`
	IsEnabled    bool     `json:"isEnabled"`
	IsBuiltin    bool     `json:"isBuiltin"`
	ExtInfo      *JSONRaw `json:"extInfo" swaggertype:"object"`
	Presentation *JSONRaw `json:"presentation" swaggertype:"object"`
	CreatedAt    *string  `json:"createdAt"`
	Views        *int64   `json:"views"`
}

func (r *CreatePageReq) UnmarshalJSON(data []byte) error {
	var aux createPageReqJSON
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	r.Title = aux.Title
	r.Description = aux.Description
	r.AISummary = aux.AISummary
	r.Content = aux.Content
	r.ShortURL = aux.ShortURL
	r.AllowComment = aux.AllowComment
	r.IsEnabled = aux.IsEnabled
	r.IsBuiltin = aux.IsBuiltin
	r.ExtInfo = aux.ExtInfo
	r.Presentation = aux.Presentation
	r.Views = aux.Views

	if aux.CreatedAt == nil {
		r.CreatedAt = nil
		return nil
	}
	if strings.TrimSpace(*aux.CreatedAt) == "" {
		now := time.Now()
		r.CreatedAt = &now
		return nil
	}
	parsed, err := time.Parse(time.RFC3339, *aux.CreatedAt)
	if err != nil {
		return err
	}
	r.CreatedAt = &parsed
	return nil
}

// UpdatePageReq 更新页面请求。
type UpdatePageReq struct {
	Title        string   `json:"title" validate:"required,max=255"`
	Description  *string  `json:"description,omitempty"`
	AISummary    *string  `json:"aiSummary,omitempty"`
	Content      string   `json:"content" validate:"required"`
	ShortURL     string   `json:"shortUrl" validate:"required"`
	AllowComment *bool    `json:"allowComment,omitempty"`
	IsEnabled    bool     `json:"isEnabled"`
	IsBuiltin    bool     `json:"isBuiltin"`
	ExtInfo      *JSONRaw `json:"extInfo,omitempty" swaggertype:"object"`
	Presentation *JSONRaw `json:"presentation,omitempty" swaggertype:"object"`
}

// ListPagesReq 页面列表查询请求。
type ListPagesReq struct {
	Page     int     `json:"page" validate:"min=1"`
	PageSize int     `json:"pageSize" validate:"min=1,max=100"`
	Enabled  *bool   `json:"enabled,omitempty"`
	Builtin  *bool   `json:"builtin,omitempty"`
	Search   *string `json:"search,omitempty"`
}

// CheckPageLatestReq 页面版本校验请求。
type CheckPageLatestReq struct {
	Hash string `json:"hash"`
}

// BatchSetPageEnabledReq 批量切换页面启用状态请求。
type BatchSetPageEnabledReq struct {
	IDs       []int64 `json:"ids"`
	IsEnabled bool    `json:"isEnabled"`
}

// BatchDeletePageReq 批量删除页面请求。
type BatchDeletePageReq struct {
	IDs []int64 `json:"ids"`
}
