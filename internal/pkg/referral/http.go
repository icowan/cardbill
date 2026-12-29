package referral

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"

	"github.com/icowan/cardbill/internal/encode"
)

// MakeHTTPHandler 创建HTTP处理器
func MakeHTTPHandler(s Service, eps Endpoints, opts []kithttp.ServerOption) http.Handler {
	r := mux.NewRouter()

	// GET /code - 获取或创建推荐码
	r.Handle("/code", kithttp.NewServer(
		eps.GetOrCreateCodeEndpoint,
		kithttp.NopRequestDecoder,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodGet)

	// GET /stats - 推荐统计
	r.Handle("/stats", kithttp.NewServer(
		eps.GetStatsEndpoint,
		kithttp.NopRequestDecoder,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodGet)

	// GET /list - 推荐列表
	r.Handle("/list", kithttp.NewServer(
		eps.GetReferralListEndpoint,
		decodeListRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodGet)

	// POST /wechat-share-config - 微信JS-SDK分享配置
	r.Handle("/wechat-share-config", kithttp.NewServer(
		eps.GetWechatShareConfigEndpoint,
		decodeShareConfigRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodPost)

	// GET /qrcode - 生成推广二维码
	r.Handle("/qrcode", kithttp.NewServer(
		eps.GetQRCodeEndpoint,
		decodeQRCodeRequest,
		encode.JsonResponse,
		opts...,
	)).Methods(http.MethodGet)

	return r
}

func decodeListRequest(_ context.Context, r *http.Request) (interface{}, error) {
	q := r.URL.Query()
	return ListRequest{
		Page:     parseIntDefault(q.Get("page"), 1),
		PageSize: parseIntDefault(q.Get("pageSize"), 20),
	}, nil
}

func decodeShareConfigRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req ShareConfigRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, encode.InvalidParams.Wrap(err)
	}
	if req.URL == "" {
		return nil, encode.InvalidParams.Wrap(fmt.Errorf("url is required"))
	}
	return req, nil
}

func decodeQRCodeRequest(_ context.Context, r *http.Request) (interface{}, error) {
	qrType := r.URL.Query().Get("type")
	if qrType == "" {
		qrType = "url"
	}
	return QRCodeRequest{
		Type: qrType,
	}, nil
}
