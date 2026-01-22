package cqrs

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Query represents a query in the CQRS pattern
type Query interface {
	// QueryName returns the name of the query
	QueryName() string
}

// QueryMetadata holds metadata for a query
type QueryMetadata struct {
	ID            string            `json:"id"`
	CorrelationID string            `json:"correlation_id"`
	UserID        string            `json:"user_id,omitempty"`
	Timestamp     time.Time         `json:"timestamp"`
	Headers       map[string]string `json:"headers,omitempty"`
}

// NewQueryMetadata creates new query metadata
func NewQueryMetadata(correlationID, userID string) QueryMetadata {
	id := uuid.New().String()
	if correlationID == "" {
		correlationID = id
	}
	return QueryMetadata{
		ID:            id,
		CorrelationID: correlationID,
		UserID:        userID,
		Timestamp:     time.Now().UTC(),
		Headers:       make(map[string]string),
	}
}

// QueryMessage wraps a query with metadata
type QueryMessage struct {
	Query    Query         `json:"query"`
	Metadata QueryMetadata `json:"metadata"`
}

// NewQueryMessage creates a new query message
func NewQueryMessage(q Query, metadata QueryMetadata) *QueryMessage {
	return &QueryMessage{
		Query:    q,
		Metadata: metadata,
	}
}

// QueryHandler handles queries and returns results
type QueryHandler[Q Query, R any] interface {
	// Handle handles the query and returns the result
	Handle(ctx context.Context, q Q) (R, error)
}

// QueryHandlerFunc is a function adapter for QueryHandler
type QueryHandlerFunc[Q Query, R any] func(ctx context.Context, q Q) (R, error)

// Handle implements QueryHandler
func (f QueryHandlerFunc[Q, R]) Handle(ctx context.Context, q Q) (R, error) {
	return f(ctx, q)
}

// PaginatedQuery represents a query with pagination
type PaginatedQuery interface {
	Query
	GetPage() int
	GetPageSize() int
	GetSortBy() string
	GetSortOrder() string
}

// Pagination holds pagination parameters
type Pagination struct {
	Page      int    `json:"page"`
	PageSize  int    `json:"page_size"`
	SortBy    string `json:"sort_by,omitempty"`
	SortOrder string `json:"sort_order,omitempty"` // "asc" or "desc"
}

// GetPage returns the page number
func (p Pagination) GetPage() int {
	if p.Page < 1 {
		return 1
	}
	return p.Page
}

// GetPageSize returns the page size
func (p Pagination) GetPageSize() int {
	if p.PageSize < 1 {
		return 10
	}
	if p.PageSize > 100 {
		return 100
	}
	return p.PageSize
}

// GetSortBy returns the sort field
func (p Pagination) GetSortBy() string {
	return p.SortBy
}

// GetSortOrder returns the sort order
func (p Pagination) GetSortOrder() string {
	if p.SortOrder != "asc" && p.SortOrder != "desc" {
		return "asc"
	}
	return p.SortOrder
}

// Offset returns the offset for database queries
func (p Pagination) Offset() int {
	return (p.GetPage() - 1) * p.GetPageSize()
}

// Limit returns the limit for database queries
func (p Pagination) Limit() int {
	return p.GetPageSize()
}

// PaginatedResult represents a paginated query result
type PaginatedResult[T any] struct {
	Items      []T   `json:"items"`
	TotalCount int64 `json:"total_count"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
	HasMore    bool  `json:"has_more"`
}

// NewPaginatedResult creates a new paginated result
func NewPaginatedResult[T any](items []T, totalCount int64, page, pageSize int) *PaginatedResult[T] {
	totalPages := int(totalCount) / pageSize
	if int(totalCount)%pageSize > 0 {
		totalPages++
	}

	return &PaginatedResult[T]{
		Items:      items,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		HasMore:    page < totalPages,
	}
}

// BaseQuery provides common query functionality
type BaseQuery struct {
	name string
}

// NewBaseQuery creates a new base query
func NewBaseQuery(name string) BaseQuery {
	return BaseQuery{name: name}
}

// QueryName returns the query name
func (q BaseQuery) QueryName() string {
	return q.name
}

// QueryMiddleware is middleware for query handlers
type QueryMiddleware[R any] func(QueryHandlerFunc[Query, R]) QueryHandlerFunc[Query, R]


