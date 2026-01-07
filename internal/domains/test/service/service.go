package service

type Service interface {
	DoSomething() string
}

type serviceImpl struct{}

func NewService() Service {
	return &serviceImpl{}
}

func (s *serviceImpl) DoSomething() string {
	return "Service is doing something!"
}
