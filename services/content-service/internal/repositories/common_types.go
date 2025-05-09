package repositories

type PaginatedResult[T any] struct {
	Data  []T
	Total int64
}
