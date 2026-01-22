package queries

import (
	"context"

	"github.com/ecommerce-cqrs/pkg/cqrs"
	"github.com/ecommerce-cqrs/pkg/errors"
	"github.com/ecommerce-cqrs/services/user-service/internal/domain"
)

// GetUserByIDQuery represents a query to get a user by ID
type GetUserByIDQuery struct {
	cqrs.BaseQuery
	UserID string `json:"user_id"`
}

// NewGetUserByIDQuery creates a new GetUserByIDQuery
func NewGetUserByIDQuery(userID string) *GetUserByIDQuery {
	return &GetUserByIDQuery{
		BaseQuery: cqrs.NewBaseQuery("GetUserByID"),
		UserID:    userID,
	}
}

// GetUserByIDHandler handles GetUserByIDQuery
type GetUserByIDHandler struct {
	readRepo domain.UserReadRepository
}

// NewGetUserByIDHandler creates a new GetUserByIDHandler
func NewGetUserByIDHandler(readRepo domain.UserReadRepository) *GetUserByIDHandler {
	return &GetUserByIDHandler{readRepo: readRepo}
}

// Handle handles the query
func (h *GetUserByIDHandler) Handle(ctx context.Context, q *GetUserByIDQuery) (*domain.UserReadModel, error) {
	user, err := h.readRepo.GetByID(ctx, q.UserID)
	if err != nil {
		return nil, errors.NotFound("user")
	}
	return user, nil
}

// GetUserByEmailQuery represents a query to get a user by email
type GetUserByEmailQuery struct {
	cqrs.BaseQuery
	Email string `json:"email"`
}

// NewGetUserByEmailQuery creates a new GetUserByEmailQuery
func NewGetUserByEmailQuery(email string) *GetUserByEmailQuery {
	return &GetUserByEmailQuery{
		BaseQuery: cqrs.NewBaseQuery("GetUserByEmail"),
		Email:     email,
	}
}

// GetUserByEmailHandler handles GetUserByEmailQuery
type GetUserByEmailHandler struct {
	readRepo domain.UserReadRepository
}

// NewGetUserByEmailHandler creates a new GetUserByEmailHandler
func NewGetUserByEmailHandler(readRepo domain.UserReadRepository) *GetUserByEmailHandler {
	return &GetUserByEmailHandler{readRepo: readRepo}
}

// Handle handles the query
func (h *GetUserByEmailHandler) Handle(ctx context.Context, q *GetUserByEmailQuery) (*domain.UserReadModel, error) {
	user, err := h.readRepo.GetByEmail(ctx, q.Email)
	if err != nil {
		return nil, errors.NotFound("user")
	}
	return user, nil
}

// ListUsersQuery represents a query to list users
type ListUsersQuery struct {
	cqrs.BaseQuery
	cqrs.Pagination
	Filters domain.UserFilters `json:"filters"`
}

// NewListUsersQuery creates a new ListUsersQuery
func NewListUsersQuery(page, pageSize int, sortBy, sortOrder string, filters domain.UserFilters) *ListUsersQuery {
	return &ListUsersQuery{
		BaseQuery: cqrs.NewBaseQuery("ListUsers"),
		Pagination: cqrs.Pagination{
			Page:      page,
			PageSize:  pageSize,
			SortBy:    sortBy,
			SortOrder: sortOrder,
		},
		Filters: filters,
	}
}

// ListUsersHandler handles ListUsersQuery
type ListUsersHandler struct {
	readRepo domain.UserReadRepository
}

// NewListUsersHandler creates a new ListUsersHandler
func NewListUsersHandler(readRepo domain.UserReadRepository) *ListUsersHandler {
	return &ListUsersHandler{readRepo: readRepo}
}

// Handle handles the query
func (h *ListUsersHandler) Handle(ctx context.Context, q *ListUsersQuery) (*cqrs.PaginatedResult[domain.UserReadModel], error) {
	return h.readRepo.List(ctx, q.Pagination, q.Filters)
}

// SearchUsersQuery represents a query to search users
type SearchUsersQuery struct {
	cqrs.BaseQuery
	cqrs.Pagination
	Query string `json:"query"`
}

// NewSearchUsersQuery creates a new SearchUsersQuery
func NewSearchUsersQuery(query string, page, pageSize int) *SearchUsersQuery {
	return &SearchUsersQuery{
		BaseQuery: cqrs.NewBaseQuery("SearchUsers"),
		Pagination: cqrs.Pagination{
			Page:     page,
			PageSize: pageSize,
		},
		Query: query,
	}
}

// SearchUsersHandler handles SearchUsersQuery
type SearchUsersHandler struct {
	readRepo domain.UserReadRepository
}

// NewSearchUsersHandler creates a new SearchUsersHandler
func NewSearchUsersHandler(readRepo domain.UserReadRepository) *SearchUsersHandler {
	return &SearchUsersHandler{readRepo: readRepo}
}

// Handle handles the query
func (h *SearchUsersHandler) Handle(ctx context.Context, q *SearchUsersQuery) (*cqrs.PaginatedResult[domain.UserReadModel], error) {
	return h.readRepo.Search(ctx, q.Query, q.Pagination)
}

// GetCurrentUserQuery represents a query to get the current user
type GetCurrentUserQuery struct {
	cqrs.BaseQuery
	UserID string `json:"user_id"`
}

// NewGetCurrentUserQuery creates a new GetCurrentUserQuery
func NewGetCurrentUserQuery(userID string) *GetCurrentUserQuery {
	return &GetCurrentUserQuery{
		BaseQuery: cqrs.NewBaseQuery("GetCurrentUser"),
		UserID:    userID,
	}
}

// GetCurrentUserHandler handles GetCurrentUserQuery
type GetCurrentUserHandler struct {
	readRepo domain.UserReadRepository
}

// NewGetCurrentUserHandler creates a new GetCurrentUserHandler
func NewGetCurrentUserHandler(readRepo domain.UserReadRepository) *GetCurrentUserHandler {
	return &GetCurrentUserHandler{readRepo: readRepo}
}

// Handle handles the query
func (h *GetCurrentUserHandler) Handle(ctx context.Context, q *GetCurrentUserQuery) (*domain.UserReadModel, error) {
	user, err := h.readRepo.GetByID(ctx, q.UserID)
	if err != nil {
		return nil, errors.NotFound("user")
	}
	return user, nil
}


