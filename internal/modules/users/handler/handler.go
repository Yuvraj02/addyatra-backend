package handler

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/users/service"
	"github.com/addyatra/backend/internal/transport/http/middleware"
	"github.com/addyatra/backend/internal/transport/http/response"
	"github.com/addyatra/backend/pkg/errorsx"
)

// Handler translates HTTP ↔ users service.
type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		response.Error(w, errorsx.ErrUnauthenticated)
		return
	}
	user, err := h.svc.GetUser(r.Context(), principal.UserID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, user)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.ListUsers(r.Context(), 50, 0)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"items": users})
}
