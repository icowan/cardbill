package financefamily

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/icowan/cardbill/internal/encode"
	financeauth "github.com/icowan/cardbill/internal/mingzhang/auth"
)

type bookRequest struct {
	BookID   string
	MemberID string
	Role     RoleRequest
	Invite   InvitationRequest
	Token    TokenRequest
}

type Endpoints struct {
	ListMembers, CreateInvitation, PreviewInvitation, AcceptInvitation endpoint.Endpoint
	UpdateMemberRole, RemoveMember, TransferOwnership, LeaveBook       endpoint.Endpoint
}

func account(ctx context.Context) (uint, error) {
	id, ok := financeauth.AccountID(ctx)
	if !ok {
		return 0, encode.NewFinanceError(encode.FinanceUnauthorized, "请先登录")
	}
	return id, nil
}

func MakeEndpoints(service Service) Endpoints {
	return Endpoints{
		ListMembers: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			v := request.(bookRequest)
			result, err := service.ListMembers(ctx, id, v.BookID)
			return encode.Response{Data: result, Error: err}, nil
		},
		CreateInvitation: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			v := request.(bookRequest)
			result, err := service.CreateInvitation(ctx, id, v.BookID, v.Invite)
			return encode.Response{Data: result, Error: err}, nil
		},
		PreviewInvitation: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			result, err := service.PreviewInvitation(ctx, id, request.(bookRequest).Token)
			return encode.Response{Data: result, Error: err}, nil
		},
		AcceptInvitation: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			result, err := service.AcceptInvitation(ctx, id, request.(bookRequest).Token)
			return encode.Response{Data: result, Error: err}, nil
		},
		UpdateMemberRole: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			v := request.(bookRequest)
			err = service.UpdateMemberRole(ctx, id, v.BookID, v.MemberID, v.Role)
			return encode.Response{Data: struct{}{}, Error: err}, nil
		},
		RemoveMember: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			v := request.(bookRequest)
			err = service.RemoveMember(ctx, id, v.BookID, v.MemberID)
			return encode.Response{Data: struct{}{}, Error: err}, nil
		},
		TransferOwnership: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			v := request.(bookRequest)
			err = service.TransferOwnership(ctx, id, v.BookID, v.MemberID)
			return encode.Response{Data: struct{}{}, Error: err}, nil
		},
		LeaveBook: func(ctx context.Context, request interface{}) (interface{}, error) {
			id, err := account(ctx)
			if err != nil {
				return encode.Response{Error: err}, nil
			}
			err = service.LeaveBook(ctx, id, request.(bookRequest).BookID)
			return encode.Response{Data: struct{}{}, Error: err}, nil
		},
	}
}
