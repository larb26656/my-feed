// Package fx declares platform HTTP composition for Uber Fx.
package fx

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/fx"

	httpx "github.com/larb26656/my-feed/backend/internal/platform/http"
)

// APIRoutes is the /api/v1 group feature modules mount on.
// Production supplies the authenticated subgroup; module fixtures supply an open group.
type APIRoutes struct{ *gin.RouterGroup }

// PublicAPI is the /api/v1 group for unauthenticated routes (auth login).
type PublicAPI struct{ *gin.RouterGroup }

// Module provides a Gin engine without listening.
var Module = fx.Module("platform.http",
	fx.Provide(httpx.NewRouter),
)

// OpenAPIGroups mounts feature and public routes on the same unauthenticated /api/v1 group.
// Used by module HTTP fixtures that omit auth middleware.
var OpenAPIGroups = fx.Module("platform.http.open_api",
	fx.Provide(provideOpenAPIGroups),
)

func provideOpenAPIGroups(r *gin.Engine) (APIRoutes, PublicAPI) {
	api := r.Group("/api/v1")
	return APIRoutes{RouterGroup: api}, PublicAPI{RouterGroup: api}
}
