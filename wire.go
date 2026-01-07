//go:build wireinject
// +build wireinject

package main

import (
	"learn-wire/configs"
	testService "learn-wire/internal/domains/test/service"
	"learn-wire/internal/handlers/test"
	"learn-wire/transport/http"
	"learn-wire/transport/http/router"

	"github.com/google/wire"
)

// Wiring for configurations.
var configurations = wire.NewSet(
	configs.Get,
)

var testDomain = wire.NewSet(
	testService.NewService,
)

var domains = wire.NewSet(
	testDomain,
)

// Wiring for routing.
var routing = wire.NewSet(
	wire.Struct(new(router.DomainHandlers), "*"),
	test.NewHandler,
	router.ProvideRouter,
)

func InitializeService() *http.HTTP {
	wire.Build(
		// configurations
		configurations,
		// database connections
		// infrastructures,
		// External domain
		// extDomains,
		// domains
		domains,
		// event domains
		// eventDomains,
		// routing
		routing,
		// Global helpers
		// sharedHelpers,
		// Middlewares
		// middlewares,
		// selected transport layer
		http.ProvideHTTP,
	)
	return &http.HTTP{}
}
