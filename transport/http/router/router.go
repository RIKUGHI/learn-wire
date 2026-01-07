package router

import "learn-wire/internal/handlers/test"

type DomainHandlers struct {
	Test test.Handler
}

type Router struct {
	DomainHandlers DomainHandlers
}

func ProvideRouter(
	domainHandlers DomainHandlers,
) Router {
	return Router{
		DomainHandlers: domainHandlers,
	}
}
