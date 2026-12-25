package handler

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/analytics/service"
	"github.com/addyatra/backend/internal/transport/http/middleware"
	"github.com/addyatra/backend/internal/transport/http/response"
	"github.com/addyatra/backend/pkg/errorsx"
)

type Handler struct{ svc *service.Service }

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) OwnerSummary(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	summary, err := h.svc.OwnerSummary(r.Context(), q.Get("range"), q.Get("from"), q.Get("to"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, summary)
}

func (h *Handler) CustomerSummary(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		response.Error(w, errorsx.ErrUnauthenticated)
		return
	}
	q := r.URL.Query()
	summary, err := h.svc.CustomerSummary(r.Context(), principal.UserID, q.Get("range"), q.Get("from"), q.Get("to"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, summary)
}
