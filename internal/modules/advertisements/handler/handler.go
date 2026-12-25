package handler

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/advertisements/model"
	"github.com/addyatra/backend/internal/modules/advertisements/service"
	usermodel "github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/internal/transport/http/middleware"
	"github.com/addyatra/backend/internal/transport/http/response"
	"github.com/addyatra/backend/pkg/errorsx"
)

type Handler struct{ svc *service.Service }

func New(svc *service.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	principal, ok := middleware.PrincipalFromContext(r.Context())
	if !ok {
		response.Error(w, errorsx.ErrUnauthenticated)
		return
	}

	var (
		items []model.Advertisement
		err   error
	)
	if principal.Role == usermodel.RoleCustomer {
		items, err = h.svc.ListAdvertisementsForOwner(r.Context(), principal.UserID, 200)
	} else {
		items, err = h.svc.ListAdvertisements(r.Context(), 200)
	}
	if err != nil {
		response.Error(w, err)
		return
	}
	if items == nil {
		items = []model.Advertisement{}
	}
	response.JSON(w, http.StatusOK, map[string]any{"items": items})
}
