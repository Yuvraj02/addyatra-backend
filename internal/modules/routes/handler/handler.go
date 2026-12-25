package handler

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/routes/model"
	"github.com/addyatra/backend/internal/modules/routes/service"
	"github.com/addyatra/backend/internal/transport/http/response"
)

type Handler struct{ svc *service.Service }

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListRoutes(r.Context(), 200)
	if err != nil {
		response.Error(w, err)
		return
	}
	if items == nil {
		items = []model.Route{}
	}
	response.JSON(w, http.StatusOK, map[string]any{"items": items})
}
