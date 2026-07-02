package service

import service_example "github.com/Fitray/go_server_template/internal/service/domain/example"

type Service struct {
	Example *service_example.Example
}

func NewService() *Service {
	return &Service{
		Example: service_example.NewExample(struct{}{}),
	}
}
