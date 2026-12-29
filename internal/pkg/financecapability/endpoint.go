package financecapability

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
)

type Endpoints struct {
	Get endpoint.Endpoint
}

func MakeEndpoints(service Service) Endpoints {
	return Endpoints{Get: func(ctx context.Context, _ interface{}) (interface{}, error) {
		response, err := service.Get(ctx)
		return encode.Response{Data: response, Error: err}, nil
	}}
}
