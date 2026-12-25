package users

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/users/handler"
	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/internal/transport/http/middleware"
)

// Register mounts users routes under /v1/users.
func Register(mux *http.ServeMux, h *handler.Handler, authenticate func(http.Handler) http.Handler) {
	mux.Handle("GET /v1/users/me", authenticate(http.HandlerFunc(h.GetMe)))
	mux.Handle("GET /v1/users", authenticate(middleware.RequireRoles(model.RoleOwner)(http.HandlerFunc(h.List))))
}
