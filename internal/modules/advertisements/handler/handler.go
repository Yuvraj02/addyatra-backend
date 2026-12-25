package handler

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/advertisements/service"
	"github.com/addyatra/backend/internal/transport/http/response"
)

type Handler struct{ svc *service.Service }

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListAdvertisements(r.Context(), 50)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"items": items})
}
