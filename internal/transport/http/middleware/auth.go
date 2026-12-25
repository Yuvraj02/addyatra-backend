package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/addyatra/backend/internal/modules/auth/service"
	"github.com/addyatra/backend/internal/modules/users/model"
	"github.com/addyatra/backend/internal/transport/http/response"
	"github.com/addyatra/backend/pkg/errorsx"
)

type principalKey struct{}

// Principal is the authenticated caller attached to the request context.
type Principal struct {
	UserID string
	Email  string
	Role   model.Role
}

// PrincipalFromContext returns the authenticated principal, if any.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

// Authenticate validates a Bearer JWT and attaches the principal.
func Authenticate(tokens *service.TokenService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				response.Error(w, errorsx.ErrUnauthenticated)
				return
			}
			raw := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			claims, err := tokens.ParseAccessToken(raw)
			if err != nil {
				response.Error(w, errorsx.ErrUnauthenticated)
				return
			}
			principal := Principal{
				UserID: claims.UserID,
				Email:  claims.Email,
				Role:   model.Role(claims.Role),
			}
			ctx := context.WithValue(r.Context(), principalKey{}, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRoles allows only the listed roles.
func RequireRoles(roles ...model.Role) func(http.Handler) http.Handler {
	allowed := make(map[model.Role]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := PrincipalFromContext(r.Context())
			if !ok {
				response.Error(w, errorsx.ErrUnauthenticated)
				return
			}
			if _, ok := allowed[principal.Role]; !ok {
				response.Error(w, errorsx.ErrPermissionDenied)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
