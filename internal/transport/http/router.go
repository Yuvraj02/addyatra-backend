package httpserver

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/addyatra/backend/internal/modules/advertisements"
	adshandler "github.com/addyatra/backend/internal/modules/advertisements/handler"
	"github.com/addyatra/backend/internal/modules/analytics"
	analyticshandler "github.com/addyatra/backend/internal/modules/analytics/handler"
	"github.com/addyatra/backend/internal/modules/auth"
	authhandler "github.com/addyatra/backend/internal/modules/auth/handler"
	authsvc "github.com/addyatra/backend/internal/modules/auth/service"
	"github.com/addyatra/backend/internal/modules/bookings"
	bookingshandler "github.com/addyatra/backend/internal/modules/bookings/handler"
	"github.com/addyatra/backend/internal/modules/businesses"
	businesseshandler "github.com/addyatra/backend/internal/modules/businesses/handler"
	"github.com/addyatra/backend/internal/modules/drivers"
	drivershandler "github.com/addyatra/backend/internal/modules/drivers/handler"
	"github.com/addyatra/backend/internal/modules/payments"
	paymentshandler "github.com/addyatra/backend/internal/modules/payments/handler"
	"github.com/addyatra/backend/internal/modules/routes"
	routeshandler "github.com/addyatra/backend/internal/modules/routes/handler"
	"github.com/addyatra/backend/internal/modules/users"
	usershandler "github.com/addyatra/backend/internal/modules/users/handler"
	"github.com/addyatra/backend/internal/modules/vehicles"
	vehicleshandler "github.com/addyatra/backend/internal/modules/vehicles/handler"
	"github.com/addyatra/backend/internal/transport/http/middleware"
	"github.com/addyatra/backend/internal/transport/http/response"
)

// Dependencies are wired once in main and passed into the router.
type Dependencies struct {
	Log               *slog.Logger
	CORSOrigins       string
	Tokens            *authsvc.TokenService
	AuthHandler       *authhandler.Handler
	UsersHandler      *usershandler.Handler
	BusinessesHandler *businesseshandler.Handler
	VehiclesHandler   *vehicleshandler.Handler
	DriversHandler    *drivershandler.Handler
	RoutesHandler     *routeshandler.Handler
	AdsHandler        *adshandler.Handler
	BookingsHandler   *bookingshandler.Handler
	PaymentsHandler   *paymentshandler.Handler
	AnalyticsHandler  *analyticshandler.Handler
}

// NewRouter builds the versioned HTTP API.
func NewRouter(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	authenticate := middleware.Authenticate(deps.Tokens)

	auth.Register(mux, deps.AuthHandler, authenticate)
	users.Register(mux, deps.UsersHandler, authenticate)
	businesses.Register(mux, deps.BusinessesHandler, authenticate)
	vehicles.Register(mux, deps.VehiclesHandler, authenticate)
	drivers.Register(mux, deps.DriversHandler, authenticate)
	routes.Register(mux, deps.RoutesHandler, authenticate)
	advertisements.Register(mux, deps.AdsHandler, authenticate)
	bookings.Register(mux, deps.BookingsHandler, authenticate)
	payments.Register(mux, deps.PaymentsHandler, authenticate)
	analytics.Register(mux, deps.AnalyticsHandler, authenticate)

	return middleware.Chain(
		mux,
		middleware.WithRecovery(deps.Log),
		middleware.WithRequestID,
		middleware.WithLogging(deps.Log),
		middleware.WithCORS(deps.CORSOrigins),
	)
}

// NewServer constructs the HTTP server with conservative timeouts.
func NewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
