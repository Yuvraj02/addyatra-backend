package routes

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/routes/handler"
	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/internal/transport/http/middleware"
)

func Register(mux *http.ServeMux, h *handler.Handler, authenticate func(http.Handler) http.Handler) {
	mux.Handle("GET /v1/routes", authenticate(middleware.RequireRoles(model.RoleOwner, model.RoleCustomer)(http.HandlerFunc(h.List))))
}
