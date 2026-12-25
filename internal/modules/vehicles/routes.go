package vehicles

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/internal/modules/vehicles/handler"
	"github.com/addyatra/backend/internal/transport/http/middleware"
)

func Register(mux *http.ServeMux, h *handler.Handler, authenticate func(http.Handler) http.Handler) {
	mux.Handle("GET /v1/vehicles", authenticate(middleware.RequireRoles(model.RoleOwner)(http.HandlerFunc(h.List))))
}
