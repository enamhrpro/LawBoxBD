package model

type ConversationFilter struct {
	Page  int    `form:"page"`
	Limit int    `form:"limit"`
	Lang  string `form:"language"`
}

func (f *ConversationFilter) Normalize() {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 20
	}
}

func (f *ConversationFilter) Offset() int {
	return (f.Page - 1) * f.Limit
}

type PagedResponse struct {
	Data       interface{} `json:"data"`
	Total      int         `json:"total"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalPages int         `json:"total_pages"`
}

func NewPagedResponse(data interface{}, total, page, limit int) PagedResponse {
	pages := total / limit
	if total%limit != 0 {
		pages++
	}
	return PagedResponse{Data: data, Total: total, Page: page, Limit: limit, TotalPages: pages}
}
