//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/Wexyuan/rapid-go/internal/handler"
	"github.com/Wexyuan/rapid-go/internal/middleware"
	"github.com/Wexyuan/rapid-go/internal/repository"
	"github.com/Wexyuan/rapid-go/internal/router"
	"github.com/Wexyuan/rapid-go/internal/server"
	"github.com/Wexyuan/rapid-go/internal/service"
	"github.com/Wexyuan/rapid-go/pkg/app"
	"github.com/Wexyuan/rapid-go/pkg/infra/config"
	"github.com/Wexyuan/rapid-go/pkg/infra/db"
	"github.com/Wexyuan/rapid-go/pkg/infra/engine"
	"github.com/Wexyuan/rapid-go/pkg/infra/logger"
	"github.com/Wexyuan/rapid-go/pkg/infra/redis"
	"github.com/Wexyuan/rapid-go/pkg/server/http"
	"github.com/Wexyuan/rapid-go/pkg/util/jwt"
	"github.com/google/wire"
)

var InfraProviderSet = wire.NewSet(
	config.NewConfig,
	logger.NewLogger,
	db.NewDB,
	redis.NewRedis,
	engine.NewEngine,
	jwt.NewJWT,
)

var RepositoryProviderSet = wire.NewSet(
	repository.NewRepository,
	repository.NewUserRepository,
)

var ServiceProviderSet = wire.NewSet(
	service.NewService,
	service.NewAuthService,
)

var HandlerProviderSet = wire.NewSet(
	handler.NewHandler,
	handler.NewAuthHandler,
)

var MiddlewareProviderSet = wire.NewSet(
	middleware.NewAuthMiddleware,
)

var RouterProviderSet = wire.NewSet(
	router.NewRouter,
)

var ServerProviderSet = wire.NewSet(
	server.NewHttpServer,
)

func NewApp(httpServer *http.Server) *app.App {
	return app.NewApp(
		app.WithServer(httpServer),
		app.WithName("rapid-go"),
	)
}

func NewWireApp() (*app.App, func(), error) {
	panic(wire.Build(
		InfraProviderSet,
		RepositoryProviderSet,
		ServiceProviderSet,
		HandlerProviderSet,
		MiddlewareProviderSet,
		RouterProviderSet,
		ServerProviderSet,
		NewApp,
	))
}
