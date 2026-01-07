package http

import (
	"learn-wire/configs"
	"learn-wire/transport/http/router"
	"net"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type HTTP struct {
	Config *configs.Config
	Router router.Router
	// State          ServerState
	mux *chi.Mux
	// DB             *postgres.Connection
	// authMiddleware httpMiddleware.AuthMiddleware
	// otelMiddleware httpMiddleware.OtelMiddleware
}

func ProvideHTTP(
	// db *postgres.Connection,
	config *configs.Config,
	router router.Router,
	// authMiddleware httpMiddleware.AuthMiddleware,
	// otelMiddleware httpMiddleware.OtelMiddleware,
) *HTTP {
	return &HTTP{
		Config: config,
		Router: router,
		// DB:             db,
		// authMiddleware: authMiddleware,
		// otelMiddleware: otelMiddleware,
	}
}

func (h *HTTP) SetupAndServe() {
	h.mux = chi.NewRouter()
	// h.setupMiddleware()
	// h.setupSwaggerDocs()
	// h.setupRoutes()
	// h.setupGracefulShutdown()
	// h.State = ServerStateReady

	// h.logServerInfo()

	// log.Info().Str("port", h.Config.Server.Port).Msg("Starting up HTTP server.")

	err := http.ListenAndServe(net.JoinHostPort("0.0.0.0", h.Config.Server.Port), h.mux)
	if err != nil {
		// logger.ErrorWithStack(err)
	}
}
