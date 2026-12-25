package handler

import (
	"net/http"
	"time"

	bookingmodel "github.com/addyatra/backend/internal/modules/bookings/model"
	"github.com/addyatra/backend/internal/modules/bookings/repository"
	"github.com/addyatra/backend/internal/modules/bookings/service"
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

	q := r.URL.Query()
	filter := repository.ListFilter{
		Status:     q.Get("status"),
		BusinessID: q.Get("business_id"),
		VehicleID:  q.Get("vehicle_id"),
		RouteID:    q.Get("route_id"),
		Limit:      500,
	}
	if principal.Role == usermodel.RoleCustomer {
		filter.CustomerUserID = principal.UserID
	}
	if from := q.Get("from"); from != "" {
		if t, err := time.Parse("2006-01-02", from); err == nil {
			filter.From = &t
		}
	}
	if to := q.Get("to"); to != "" {
		if t, err := time.Parse("2006-01-02", to); err == nil {
			end := t.Add(24 * time.Hour)
			filter.To = &end
		}
	}

	items, err := h.svc.ListBookingsFiltered(r.Context(), filter)
	if err != nil {
		response.Error(w, err)
		return
	}
	if items == nil {
		items = []bookingmodel.Booking{}
	}
	response.JSON(w, http.StatusOK, map[string]any{"items": items})
}
