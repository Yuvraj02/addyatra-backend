package auth

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/auth/handler"
	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/internal/transport/http/middleware"
)

// Register mounts auth routes under /v1/auth.
func Register(mux *http.ServeMux, h *handler.Handler, authenticate func(http.Handler) http.Handler) {
	mux.HandleFunc("POST /v1/auth/register/customer", h.RegisterCustomer)
	mux.HandleFunc("POST /v1/auth/login", h.Login)

	mux.Handle("POST /v1/auth/register/driver", authenticate(
		middleware.RequireRoles(model.RoleOwner)(http.HandlerFunc(h.RegisterDriver)),
	))
	mux.Handle("POST /v1/auth/register/owner", authenticate(
		middleware.RequireRoles(model.RoleOwner)(http.HandlerFunc(h.RegisterOwner)),
	))
}
