package glue

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gitlab.com/microservices3192527/wallet/internal/constants"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

type Router struct {
	Method      string
	Path        string
	Handler     http.HandlerFunc
	Middlewares []func(http.Handler) http.Handler
	Realm       []constants.Realm
}

func RegisterRoute(
	r chi.Router,
	routes []Router,
	logger logger.Logger,
) {
	for _, route := range routes {
		for _, realm := range route.Realm {
			var handler http.Handler = route.Handler
			endpoint := route.Path

			switch realm {
			case constants.User, constants.Admin:
			default:
				logger.Fatal(context.Background(), fmt.Sprintf("Invalid Realm %s Registered on Route", realm))
			}

			for i := len(route.Middlewares) - 1; i >= 0; i-- {
				handler = route.Middlewares[i](handler)
			}

			r.Method(route.Method, endpoint, handler)
		}
	}
}
