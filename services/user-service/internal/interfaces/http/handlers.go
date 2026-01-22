package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/ecommerce-cqrs/pkg/errors"
	"github.com/ecommerce-cqrs/pkg/logger"
	"github.com/ecommerce-cqrs/pkg/middleware"
	"github.com/ecommerce-cqrs/services/user-service/internal/application/commands"
	"github.com/ecommerce-cqrs/services/user-service/internal/application/queries"
	"github.com/ecommerce-cqrs/services/user-service/internal/domain"
)

// Handlers holds HTTP handlers
type Handlers struct {
	logger             *logger.Logger
	registerHandler    *commands.RegisterUserHandler
	updateHandler      *commands.UpdateProfileHandler
	changePassHandler  *commands.ChangePasswordHandler
	addAddressHandler  *commands.AddAddressHandler
	loginHandler       *commands.LoginHandler
	refreshHandler     *commands.RefreshTokenHandler
	getUserHandler     *queries.GetUserByIDHandler
	listUsersHandler   *queries.ListUsersHandler
	searchUsersHandler *queries.SearchUsersHandler
}

// NewHandlers creates new HTTP handlers
func NewHandlers(
	log *logger.Logger,
	registerHandler *commands.RegisterUserHandler,
	updateHandler *commands.UpdateProfileHandler,
	changePassHandler *commands.ChangePasswordHandler,
	addAddressHandler *commands.AddAddressHandler,
	loginHandler *commands.LoginHandler,
	refreshHandler *commands.RefreshTokenHandler,
	getUserHandler *queries.GetUserByIDHandler,
	listUsersHandler *queries.ListUsersHandler,
	searchUsersHandler *queries.SearchUsersHandler,
) *Handlers {
	return &Handlers{
		logger:             log,
		registerHandler:    registerHandler,
		updateHandler:      updateHandler,
		changePassHandler:  changePassHandler,
		addAddressHandler:  addAddressHandler,
		loginHandler:       loginHandler,
		refreshHandler:     refreshHandler,
		getUserHandler:     getUserHandler,
		listUsersHandler:   listUsersHandler,
		searchUsersHandler: searchUsersHandler,
	}
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Register handles user registration
func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, errors.InvalidInput("invalid request body"))
		return
	}

	cmd := commands.NewRegisterUserCommand(req.Email, req.Password, req.FirstName, req.LastName)
	result, err := h.registerHandler.Handle(r.Context(), cmd)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusCreated, result)
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login handles user login
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, errors.InvalidInput("invalid request body"))
		return
	}

	cmd := commands.NewLoginCommand(req.Email, req.Password)
	result, err := h.loginHandler.Handle(r.Context(), cmd)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// RefreshTokenRequest represents a refresh token request
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// RefreshToken handles token refresh
func (h *Handlers) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, errors.InvalidInput("invalid request body"))
		return
	}

	cmd := commands.NewRefreshTokenCommand(req.RefreshToken)
	result, err := h.refreshHandler.Handle(r.Context(), cmd)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// GetCurrentUser handles getting the current user
func (h *Handlers) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, errors.Unauthorized(""))
		return
	}

	query := queries.NewGetUserByIDQuery(userID)
	user, err := h.getUserHandler.Handle(r.Context(), query)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, user)
}

// GetUser handles getting a user by ID
func (h *Handlers) GetUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	if userID == "" {
		h.writeError(w, errors.InvalidInput("user id is required"))
		return
	}

	query := queries.NewGetUserByIDQuery(userID)
	user, err := h.getUserHandler.Handle(r.Context(), query)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, user)
}

// UpdateProfileRequest represents an update profile request
type UpdateProfileRequest struct {
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Phone     string `json:"phone,omitempty"`
}

// UpdateProfile handles profile updates
func (h *Handlers) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, errors.Unauthorized(""))
		return
	}

	var req UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, errors.InvalidInput("invalid request body"))
		return
	}

	cmd := commands.NewUpdateProfileCommand(userID, req.FirstName, req.LastName, req.Phone)
	result, err := h.updateHandler.Handle(r.Context(), cmd)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// ChangePasswordRequest represents a change password request
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// ChangePassword handles password changes
func (h *Handlers) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, errors.Unauthorized(""))
		return
	}

	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, errors.InvalidInput("invalid request body"))
		return
	}

	cmd := commands.NewChangePasswordCommand(userID, req.CurrentPassword, req.NewPassword)
	result, err := h.changePassHandler.Handle(r.Context(), cmd)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// AddAddressRequest represents an add address request
type AddAddressRequest struct {
	Label      string `json:"label"`
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
	IsDefault  bool   `json:"is_default"`
}

// AddAddress handles adding an address
func (h *Handlers) AddAddress(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, errors.Unauthorized(""))
		return
	}

	var req AddAddressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, errors.InvalidInput("invalid request body"))
		return
	}

	cmd := commands.NewAddAddressCommand(userID, req.Label, req.Street, req.City, req.State, req.PostalCode, req.Country, req.IsDefault)
	result, err := h.addAddressHandler.Handle(r.Context(), cmd)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusCreated, result)
}

// ListUsers handles listing users
func (h *Handlers) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	sortBy := r.URL.Query().Get("sort_by")
	sortOrder := r.URL.Query().Get("sort_order")
	status := r.URL.Query().Get("status")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	filters := domain.UserFilters{
		Status: status,
	}

	query := queries.NewListUsersQuery(page, pageSize, sortBy, sortOrder, filters)
	result, err := h.listUsersHandler.Handle(r.Context(), query)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// SearchUsers handles searching users
func (h *Handlers) SearchUsers(w http.ResponseWriter, r *http.Request) {
	searchQuery := r.URL.Query().Get("q")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	query := queries.NewSearchUsersQuery(searchQuery, page, pageSize)
	result, err := h.searchUsersHandler.Handle(r.Context(), query)
	if err != nil {
		h.writeError(w, err)
		return
	}

	h.writeJSON(w, http.StatusOK, result)
}

// Health handles health check
func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "user-service",
	})
}

// writeJSON writes a JSON response
func (h *Handlers) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes an error response
func (h *Handlers) writeError(w http.ResponseWriter, err error) {
	appErr := errors.GetAppError(err)
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.HTTPStatus)
	
	response := map[string]interface{}{
		"error": map[string]interface{}{
			"code":    appErr.Code,
			"message": appErr.Message,
		},
	}
	
	if appErr.Details != nil {
		response["error"].(map[string]interface{})["details"] = appErr.Details
	}
	
	json.NewEncoder(w).Encode(response)
}


