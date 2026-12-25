package drivers

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/drivers/handler"
	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/internal/transport/http/middleware"
)

func Register(mux *http.ServeMux, h *handler.Handler, authenticate func(http.Handler) http.Handler) {
	mux.Handle("GET /v1/drivers", authenticate(middleware.RequireRoles(model.RoleOwner)(http.HandlerFunc(h.List))))
}
