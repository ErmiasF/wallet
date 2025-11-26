package routing

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"gitlab.com/microservices3192527/wallet/internal/constants"
	"gitlab.com/microservices3192527/wallet/internal/glue"
	"gitlab.com/microservices3192527/wallet/internal/handlers/middleware"
	"gitlab.com/microservices3192527/wallet/internal/handlers/rest/user"
	"gitlab.com/microservices3192527/wallet/platform/logger"
)

func InitializeUserRoutes(router chi.Router, handler user.Handler, logger logger.Logger) {
	r := chi.NewRouter()

	userRoutes := []glue.Router{
		{
			Method:  "POST",
			Path:    "/",
			Handler: handler.CreateUser,
			Realm:   []constants.Realm{constants.User},
		},
		{
			Method:  "GET",
			Path:    "/{userID}",
			Handler: handler.GetUserByID,
			Realm:   []constants.Realm{constants.User},
		},
		{
			Method:  "PUT",
			Path:    "/{userID}",
			Handler: handler.UpdateUser,
			Realm:   []constants.Realm{constants.User},
		},
		{
			Method:  "DELETE",
			Path:    "/{userID}",
			Handler: handler.DeleteUser,
			Realm:   []constants.Realm{constants.User},
		},
		{
			Method:      "GET",
			Path:        "/",
			Handler:     handler.ListUsers,
			Middlewares: []func(http.Handler) http.Handler{middleware.ParseAdvancedQuery},
			Realm:       []constants.Realm{constants.User},
		},
		{
			Method:  "PUT",
			Path:    "/kyc-status",
			Handler: handler.UpdateUserKYCStatus,
			Realm:   []constants.Realm{constants.User},
		},
		{
			Method:  "GET",
			Path:    "/by-email/{email}",
			Handler: handler.GetUserByEmail,
			Realm:   []constants.Realm{constants.User},
		},
		{
			Method:  "GET",
			Path:    "/by-phone-number/{phoneNumber}",
			Handler: handler.GetUserByPhoneNumber,
			Realm:   []constants.Realm{constants.User},
		},
		{
			Method:  "GET",
			Path:    "/by-username/{username}",
			Handler: handler.GetUserByUsername,
			Realm:   []constants.Realm{constants.User},
		},
		{
			Method:  "POST",
			Path:    "/get",
			Handler: handler.GetUser,
			Realm:   []constants.Realm{constants.User},
		},
	}

	glue.RegisterRoute(r, userRoutes, logger)
	router.Mount("/users", r)
}
