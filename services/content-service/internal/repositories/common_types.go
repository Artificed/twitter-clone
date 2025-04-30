package repositories

// PaginatedResult holds the results of a paginated query.
type PaginatedResult[T any] struct {
	Data  []T
	Total int64
}
