package pagination

import (
	"net/http"
	"strconv"
)

// Params represents pagination parameters using offset/limit convention
type Params struct {
	Page    int   `json:"page"`
	PerPage int   `json:"per_page"`
	Offset  int   `json:"offset"`
	Total   int64 `json:"-"`
}

// Meta represents pagination metadata for API responses
type Meta struct {
	Page      int   `json:"page"`
	PerPage   int   `json:"per_page"`
	TotalData int64 `json:"total_data"`
	TotalPage int   `json:"total_page"`
	HasNext   bool  `json:"has_next"`
	HasPrev   bool  `json:"has_prev"`
}

const (
	DefaultPage    = 1
	DefaultPerPage = 10
	MaxPerPage     = 100
)

// FromRequest extracts pagination parameters from HTTP request query params
// page/per_page
func FromRequest(r *http.Request) Params {
	page := parseIntOr(r.URL.Query().Get("page"), DefaultPage)
	perPage := parseIntOr(r.URL.Query().Get("per_page"), DefaultPerPage)

	// Validate boundaries
	if page < 0 {
		page = DefaultPage
	}
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}

	return Params{
		Page:    page,
		PerPage: perPage,
		Offset:  (page - 1) * perPage,
	}
}

// NewMeta creates pagination metadata from params and total count
func NewMeta(params Params, totalData int64) Meta {
	return Meta{
		Page:      params.Page,
		PerPage:   params.PerPage,
		TotalData: totalData,
		TotalPage: int(totalData/int64(params.PerPage)) + 1,
		HasNext:   params.Page < int(totalData/int64(params.PerPage))+1,
		HasPrev:   params.Page > 1,
	}
}

// parseIntOr parses an integer from string or returns default value
func parseIntOr(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return val
}
