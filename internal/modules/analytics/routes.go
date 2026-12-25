package analytics

import (
	"net/http"

	"github.com/addyatra/backend/internal/modules/analytics/handler"
	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/internal/transport/http/middleware"
)

func Register(mux *http.ServeMux, h *handler.Handler, authenticate func(http.Handler) http.Handler) {
	mux.Handle("GET /v1/analytics/owner/summary", authenticate(
		middleware.RequireRoles(model.RoleOwner)(http.HandlerFunc(h.OwnerSummary)),
	))
	mux.Handle("GET /v1/analytics/customer/summary", authenticate(
		middleware.RequireRoles(model.RoleCustomer, model.RoleOwner)(http.HandlerFunc(h.CustomerSummary)),
	))
}
