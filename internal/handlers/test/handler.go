package test

import "learn-wire/internal/domains/test/service"

type Handler struct {
	service service.Service
}

func NewHandler(
	service service.Service,
) Handler {
	return Handler{
		service: service,
	}
}

func (h Handler) HandleRequest() string {
	return h.service.DoSomething()
}
