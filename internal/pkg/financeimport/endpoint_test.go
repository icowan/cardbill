package financeimport

import (
	"context"
	"errors"
	"testing"

	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
	"github.com/icowan/cardbill/internal/repository/types"
	service "github.com/icowan/cardbill/internal/services/financeimport"
	"github.com/stretchr/testify/require"
)

func TestFinanceImportEndpointsPreserveBookForbidden(t *testing.T) {
	for _, test := range []struct {
		name string
		call func(Endpoints, context.Context) (interface{}, error)
	}{
		{name: "create", call: func(e Endpoints, ctx context.Context) (interface{}, error) {
			return e.Create(ctx, requestEnvelope{BookID: "book-1", Create: service.CreateRequest{}})
		}},
		{name: "get", call: func(e Endpoints, ctx context.Context) (interface{}, error) {
			return e.GetJob(ctx, requestEnvelope{BookID: "book-1", JobID: "job-1"})
		}},
		{name: "preview", call: func(e Endpoints, ctx context.Context) (interface{}, error) {
			return e.Preview(ctx, requestEnvelope{BookID: "book-1", JobID: "job-1"})
		}},
		{name: "confirm", call: func(e Endpoints, ctx context.Context) (interface{}, error) {
			return e.Confirm(ctx, requestEnvelope{BookID: "book-1", JobID: "job-1"})
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			endpoints := MakeEndpoints(forbiddenService{})
			ctx := financeauth.WithAccountID(context.Background(), 99)
			response, err := test.call(endpoints, ctx)
			require.NoError(t, err)
			envelope := response.(encode.Response)
			financeErr := encode.AsFinanceError(envelope.Error)
			require.Equal(t, encode.FinanceForbidden, financeErr.Code)
			require.Equal(t, 403, financeErr.HTTPStatus)
		})
	}
}

type forbiddenService struct{}

func (forbiddenService) Create(context.Context, uint, string, service.CreateRequest) (*service.JobResponse, error) {
	return nil, encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
}
func (forbiddenService) GetJob(context.Context, uint, string, string) (*service.JobResponse, error) {
	return nil, encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
}
func (forbiddenService) Preview(context.Context, uint, string, string) (*service.PreviewResponse, error) {
	return nil, encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
}
func (forbiddenService) UpdateMapping(context.Context, uint, string, string, service.MappingRequest) (*service.PreviewResponse, error) {
	return nil, errors.New("unexpected mapping call")
}
func (forbiddenService) Confirm(context.Context, uint, string, string, service.ConfirmRequest) (*service.ConfirmResponse, error) {
	return nil, encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
}
func (forbiddenService) Cancel(context.Context, uint, string, string) error {
	return encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
}
func (forbiddenService) ProcessLeasedJob(context.Context, types.FinanceIngestionJob, service.BookSettings, string) error {
	return errors.New("unexpected worker call")
}
func (forbiddenService) FailLeasedJob(context.Context, types.FinanceIngestionJob, service.BookSettings, string, string, string) error {
	return errors.New("unexpected worker call")
}
