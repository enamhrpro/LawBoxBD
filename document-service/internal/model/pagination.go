package model

type PageQuery struct {
	Page  int `form:"page"`
	Limit int `form:"limit"`
}

func (p *PageQuery) Normalize() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Limit < 1 || p.Limit > 100 {
		p.Limit = 20
	}
}

func (p *PageQuery) Offset() int {
	return (p.Page - 1) * p.Limit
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
