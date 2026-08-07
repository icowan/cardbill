package financeexport

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
)

func RegisterRoutes(r *mux.Router, endpoints Endpoints, auth func(http.Handler) http.Handler) {
	options := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/profile/data-exports", auth(kithttp.NewServer(endpoints.Create, decodeCreate, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/profile/data-exports/{exportId}", auth(kithttp.NewServer(endpoints.Get, decodeGet, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/profile/data-exports/{exportId}/download-token", auth(kithttp.NewServer(endpoints.DownloadToken, decodeExportID, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/profile/data-exports/{exportId}/download", auth(kithttp.NewServer(endpoints.Download, decodeDownload, encodeDownload, options...))).Methods(http.MethodGet)
}

func decodeCreate(_ context.Context, httpRequest *http.Request) (interface{}, error) {
	var payload CreateRequest
	if err := json.NewDecoder(httpRequest.Body).Decode(&payload); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return request{Create: payload}, nil
}

func decodeGet(ctx context.Context, httpRequest *http.Request) (interface{}, error) {
	return decodeExportID(ctx, httpRequest)
}

func decodeExportID(_ context.Context, httpRequest *http.Request) (interface{}, error) {
	return request{ExportID: mux.Vars(httpRequest)["exportId"]}, nil
}

func decodeDownload(_ context.Context, httpRequest *http.Request) (interface{}, error) {
	return request{ExportID: mux.Vars(httpRequest)["exportId"], Token: httpRequest.URL.Query().Get("token")}, nil
}

func encodeDownload(ctx context.Context, writer http.ResponseWriter, response interface{}) error {
	wrapped, ok := response.(encode.Response)
	if !ok {
		return encode.FinanceJSONResponse(ctx, writer, encode.Response{Error: encode.NewFinanceError(encode.FinanceInternal, "导出归档暂不可用")})
	}
	if wrapped.Error != nil {
		return encode.FinanceJSONResponse(ctx, writer, wrapped)
	}
	download, ok := wrapped.Data.(*DownloadArchive)
	if !ok || download.Reader == nil {
		return encode.FinanceJSONResponse(ctx, writer, encode.Response{Error: encode.NewFinanceError(encode.FinanceInternal, "导出归档暂不可用")})
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": download.FileName})
	writer.Header().Set("Content-Type", "application/zip")
	writer.Header().Set("Content-Disposition", disposition)
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.WriteHeader(http.StatusOK)
	_, copyErr := io.Copy(writer, download.Reader)
	closeErr := download.Reader.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
