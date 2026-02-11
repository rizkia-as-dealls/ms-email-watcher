package usecase

import "github.com/Sejutacita/ms-email-watcher/internal/pkg/pagination"

type PaginationResult[T any] struct {
	Data       []T
	Pagination pagination.Meta
}
