package financefamily

import (
	"context"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
)

func RegisterRoutes(r *mux.Router, endpoints Endpoints, auth func(http.Handler) http.Handler) {
	options := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/books/{bookId}/members", auth(kithttp.NewServer(endpoints.ListMembers, decodeBook, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/invitations", auth(kithttp.NewServer(endpoints.CreateInvitation, decodeInvitation, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/invitations/preview", auth(kithttp.NewServer(endpoints.PreviewInvitation, decodeToken, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/invitations/accept", auth(kithttp.NewServer(endpoints.AcceptInvitation, decodeToken, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/members/{memberId}", auth(kithttp.NewServer(endpoints.UpdateMemberRole, decodeRole, encode.FinanceJSONResponse, options...))).Methods(http.MethodPatch, http.MethodPut)
	r.Handle("/books/{bookId}/members/{memberId}", auth(kithttp.NewServer(endpoints.RemoveMember, decodeBook, encode.FinanceJSONResponse, options...))).Methods(http.MethodDelete)
	r.Handle("/books/{bookId}/ownership-transfer", auth(kithttp.NewServer(endpoints.TransferOwnership, decodeOwnershipTransfer, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/leave", auth(kithttp.NewServer(endpoints.LeaveBook, decodeBook, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
}

func decodeBook(_ context.Context, request *http.Request) (interface{}, error) {
	return bookRequest{BookID: mux.Vars(request)["bookId"], MemberID: mux.Vars(request)["memberId"]}, nil
}

func decodeInvitation(_ context.Context, request *http.Request) (interface{}, error) {
	var invite InvitationRequest
	if err := json.NewDecoder(request.Body).Decode(&invite); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return bookRequest{BookID: mux.Vars(request)["bookId"], Invite: invite}, nil
}

func decodeToken(_ context.Context, request *http.Request) (interface{}, error) {
	var token TokenRequest
	if err := json.NewDecoder(request.Body).Decode(&token); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return bookRequest{Token: token}, nil
}

func decodeRole(_ context.Context, request *http.Request) (interface{}, error) {
	var role RoleRequest
	if err := json.NewDecoder(request.Body).Decode(&role); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return bookRequest{BookID: mux.Vars(request)["bookId"], MemberID: mux.Vars(request)["memberId"], Role: role}, nil
}

func decodeOwnershipTransfer(_ context.Context, request *http.Request) (interface{}, error) {
	var payload struct {
		MemberID string `json:"memberId"`
	}
	if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return bookRequest{BookID: mux.Vars(request)["bookId"], MemberID: payload.MemberID}, nil
}
