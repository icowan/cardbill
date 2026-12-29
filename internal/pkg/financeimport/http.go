package financeimport

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/repository/financeimportstate"
	"github.com/icowan/cardbill/internal/repository/financeingestion"
	service "github.com/icowan/cardbill/internal/services/financeimport"
	"github.com/icowan/cardbill/internal/services/financestorage"
)

func RegisterRoutes(router *mux.Router, endpoints Endpoints, auth func(http.Handler) http.Handler) {
	options := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	router.Handle("/books/{bookId}/imports", auth(kithttp.NewServer(endpoints.Create, decodeCreate, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	router.Handle("/books/{bookId}/imports/{jobId}", auth(kithttp.NewServer(endpoints.GetJob, decodeJob, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	router.Handle("/books/{bookId}/imports/{jobId}/preview", auth(kithttp.NewServer(endpoints.Preview, decodeJob, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	router.Handle("/books/{bookId}/imports/{jobId}/mapping", auth(kithttp.NewServer(endpoints.UpdateMapping, decodeMapping, encode.FinanceJSONResponse, options...))).Methods(http.MethodPut)
	router.Handle("/books/{bookId}/imports/{jobId}/confirm", auth(kithttp.NewServer(endpoints.Confirm, decodeConfirm, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	router.Handle("/books/{bookId}/imports/{jobId}/cancel", auth(kithttp.NewServer(endpoints.Cancel, decodeJob, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
}

func decodeCreate(_ context.Context, r *http.Request) (interface{}, error) {
	bookID, err := pathUUID(mux.Vars(r), "bookId")
	if err != nil {
		return nil, err
	}
	if err := r.ParseMultipartForm(12 * 1024 * 1024); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "multipart 请求无效")
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请提供导入文件")
	}
	request := service.CreateRequest{
		File:              file,
		MIMEType:          header.Header.Get("Content-Type"),
		Source:            service.Source(strings.TrimSpace(r.FormValue("source"))),
		DefaultAccountID:  strings.TrimSpace(r.FormValue("defaultAccountId")),
		DefaultCategoryID: strings.TrimSpace(r.FormValue("defaultCategoryId")),
		SourceCurrency:    strings.TrimSpace(r.FormValue("sourceCurrency")),
	}
	if request.MIMEType == "" {
		request.MIMEType = mimeForFilename(header.Filename)
	}
	if mapping := strings.TrimSpace(r.FormValue("mapping")); mapping != "" {
		if len(mapping) > 64*1024 {
			_ = file.Close()
			return nil, encode.NewFinanceError(encode.FinanceValidation, "字段映射过大")
		}
		if err := json.Unmarshal([]byte(mapping), &request.Mapping); err != nil {
			_ = file.Close()
			return nil, encode.NewFinanceError(encode.FinanceValidation, "字段映射无效")
		}
	}
	return requestEnvelope{BookID: bookID, Create: request}, nil
}

func decodeJob(_ context.Context, r *http.Request) (interface{}, error) {
	vars := mux.Vars(r)
	bookID, err := pathUUID(vars, "bookId")
	if err != nil {
		return nil, err
	}
	jobID, err := pathUUID(vars, "jobId")
	if err != nil {
		return nil, err
	}
	return requestEnvelope{BookID: bookID, JobID: jobID}, nil
}

func decodeMapping(_ context.Context, r *http.Request) (interface{}, error) {
	vars := mux.Vars(r)
	bookID, err := pathUUID(vars, "bookId")
	if err != nil {
		return nil, err
	}
	jobID, err := pathUUID(vars, "jobId")
	if err != nil {
		return nil, err
	}
	var request service.MappingRequest
	if err := decodeJSON(r, &request); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "字段映射请求无效")
	}
	return requestEnvelope{BookID: bookID, JobID: jobID, Mapping: request}, nil
}

func decodeConfirm(_ context.Context, r *http.Request) (interface{}, error) {
	vars := mux.Vars(r)
	bookID, err := pathUUID(vars, "bookId")
	if err != nil {
		return nil, err
	}
	jobID, err := pathUUID(vars, "jobId")
	if err != nil {
		return nil, err
	}
	var request service.ConfirmRequest
	if err := decodeJSON(r, &request); err != nil && !errors.Is(err, io.EOF) {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "确认请求无效")
	}
	return requestEnvelope{BookID: bookID, JobID: jobID, Confirm: request}, nil
}

func pathUUID(vars map[string]string, key string) (string, error) {
	value := vars[key]
	if err := uuid.Validate(value); err != nil {
		return "", encode.NewFinanceError(encode.FinanceValidation, key+" 必须是有效 UUID")
	}
	return value, nil
}

func decodeJSON(r *http.Request, target interface{}) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 128*1024))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func mimeForFilename(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".csv":
		return "text/csv"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".pdf":
		return "application/pdf"
	default:
		return ""
	}
}

func mapError(err error) error {
	if err == nil {
		return nil
	}
	var financeErr *encode.FinanceError
	if errors.As(err, &financeErr) {
		return financeErr
	}
	switch {
	case errors.Is(err, service.ErrFeatureUnavailable):
		return encode.NewFinanceError(encode.FinanceFeatureUnavailable, "该文件格式暂未开放")
	case errors.Is(err, service.ErrStateStoreNotConfigured):
		return encode.NewFinanceError(encode.FinanceInternal, "导入状态存储未配置")
	case errors.Is(err, service.ErrUnsupportedFormat), errors.Is(err, service.ErrInvalidInput), errors.Is(err, financestorage.ErrUnsupportedMIME), errors.Is(err, financestorage.ErrContentTypeMismatch), errors.Is(err, financestorage.ErrInvalidContent), errors.Is(err, financestorage.ErrObjectTooLarge):
		return encode.NewFinanceError(encode.FinanceValidation, "导入文件或参数无效")
	case errors.Is(err, financeingestion.ErrForbidden):
		return encode.NewFinanceError(encode.FinanceForbidden, "无权访问该账本")
	case errors.Is(err, financeimportstate.ErrForbidden):
		return encode.NewFinanceError(encode.FinanceForbidden, "无权访问该导入任务")
	case errors.Is(err, financeimportstate.ErrNotFound):
		return encode.NewFinanceError(encode.FinanceNotFound, "导入任务不存在")
	case errors.Is(err, financeimportstate.ErrValidation):
		return encode.NewFinanceError(encode.FinanceValidation, "导入状态无效")
	case errors.Is(err, financeingestion.ErrNotFound), errors.Is(err, service.ErrStateNotFound):
		return encode.NewFinanceError(encode.FinanceNotFound, "导入任务不存在")
	case errors.Is(err, financeingestion.ErrValidation):
		return encode.NewFinanceError(encode.FinanceValidation, "导入参数无效")
	case errors.Is(err, financeingestion.ErrConflict), errors.Is(err, financeingestion.ErrInvalidState), errors.Is(err, financeingestion.ErrLeaseLost):
		return encode.NewFinanceError(encode.FinanceConflict, "导入任务状态已变化")
	default:
		return encode.NewFinanceError(encode.FinanceInternal, "导入服务暂时不可用")
	}
}
