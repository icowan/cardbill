package financerecognition

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/icowan/cardbill/internal/encode"
	"github.com/icowan/cardbill/internal/services/financestorage"
)

func RegisterRoutes(r *mux.Router, endpoints Endpoints, auth func(http.Handler) http.Handler) {
	options := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encode.FinanceErrorEncoder)}
	r.Handle("/books/{bookId}/recognition/jobs", auth(kithttp.NewServer(endpoints.CreateJob, decodeCreate, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/recognition/jobs", auth(kithttp.NewServer(endpoints.ListJobs, decodeListJobs, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/recognition/jobs/{jobId}", auth(kithttp.NewServer(endpoints.GetJob, decodeJob, encode.FinanceJSONResponse, options...))).Methods(http.MethodGet)
	r.Handle("/books/{bookId}/recognition/jobs/{jobId}/cancel", auth(kithttp.NewServer(endpoints.CancelJob, decodeJob, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
	r.Handle("/books/{bookId}/recognition/jobs/{jobId}/drafts/{draftId}", auth(kithttp.NewServer(endpoints.UpdateDraft, decodeDraft, encode.FinanceJSONResponse, options...))).Methods(http.MethodPatch, http.MethodPut)
	r.Handle("/books/{bookId}/recognition/jobs/{jobId}/confirm", auth(kithttp.NewServer(endpoints.Confirm, decodeConfirm, encode.FinanceJSONResponse, options...))).Methods(http.MethodPost)
}

func decodeCreate(_ context.Context, httpRequest *http.Request) (interface{}, error) {
	bookID, err := pathUUID(mux.Vars(httpRequest), "bookId")
	if err != nil {
		return nil, err
	}
	value := request{BookID: bookID}
	contentType := httpRequest.Header.Get("Content-Type")
	if strings.HasPrefix(strings.ToLower(contentType), "multipart/form-data") {
		if err := httpRequest.ParseMultipartForm(financestorage.MaxObjectSize + 64*1024); err != nil {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "上传文件无效")
		}
		var headers []*multipart.FileHeader
		if httpRequest.MultipartForm != nil {
			headers = httpRequest.MultipartForm.File["file"]
			if len(headers) == 0 {
				for _, candidates := range httpRequest.MultipartForm.File {
					headers = candidates
					break
				}
			}
		}
		if len(headers) != 1 {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "请上传一个凭证文件")
		}
		file, err := headers[0].Open()
		if err != nil {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "上传文件无效")
		}
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, financestorage.MaxObjectSize+1))
		if err != nil || len(data) > int(financestorage.MaxObjectSize) {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "文件不能超过 10 MiB")
		}
		declaredMIME, err := multipartMIME(headers[0].Header.Get("Content-Type"), headers[0].Filename)
		if err != nil {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "上传文件格式无效")
		}
		return valueWithCreate(value, CreateInput{Source: strings.TrimSpace(httpRequest.FormValue("source")), MIMEType: declaredMIME, Data: data}), nil
	}
	body, err := io.ReadAll(io.LimitReader(httpRequest.Body, 64*1024+1))
	if err != nil || len(body) > 64*1024 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "剪贴板文本无效")
	}
	var payload struct {
		Text          string `json:"text"`
		ClipboardText string `json:"clipboardText"`
		Source        string `json:"source"`
	}
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	if strings.TrimSpace(payload.Text) == "" {
		payload.Text = payload.ClipboardText
	}
	if strings.TrimSpace(payload.Text) == "" {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "剪贴板文本不能为空")
	}
	return valueWithCreate(value, CreateInput{Source: payload.Source, Text: payload.Text}), nil
}

func decodeListJobs(_ context.Context, httpRequest *http.Request) (interface{}, error) {
	bookID, err := pathUUID(mux.Vars(httpRequest), "bookId")
	if err != nil {
		return nil, err
	}
	list := ListJobsRequest{Limit: 20}
	for _, raw := range httpRequest.URL.Query()["statuses"] {
		for _, value := range strings.Split(raw, ",") {
			if status := strings.TrimSpace(value); status != "" {
				list.Statuses = append(list.Statuses, status)
			}
		}
	}
	if rawLimit := strings.TrimSpace(httpRequest.URL.Query().Get("limit")); rawLimit != "" {
		limit, parseErr := strconv.Atoi(rawLimit)
		if parseErr != nil || limit < 1 || limit > 50 {
			return nil, encode.NewFinanceError(encode.FinanceValidation, "limit 必须在 1 到 50 之间")
		}
		list.Limit = limit
	}
	return request{BookID: bookID, List: list}, nil
}

func multipartMIME(declared, filename string) (string, error) {
	extensionMIME, ok := multipartExtensionMIME(filepath.Ext(filename))
	if !ok {
		return "", encode.NewFinanceError(encode.FinanceValidation, "上传文件格式无效")
	}
	declared = strings.TrimSpace(declared)
	if declared == "" || strings.EqualFold(declared, "application/octet-stream") {
		return extensionMIME, nil
	}
	mediaType, _, err := mime.ParseMediaType(declared)
	if err != nil || !strings.EqualFold(mediaType, extensionMIME) {
		return "", encode.NewFinanceError(encode.FinanceValidation, "上传文件格式无效")
	}
	return declared, nil
}

func multipartExtensionMIME(extension string) (string, bool) {
	switch strings.ToLower(extension) {
	case ".png":
		return "image/png", true
	case ".jpg", ".jpeg":
		return "image/jpeg", true
	case ".pdf":
		return "application/pdf", true
	default:
		return "", false
	}
}

func valueWithCreate(value request, input CreateInput) request {
	value.Create = input
	return value
}

func decodeJob(_ context.Context, httpRequest *http.Request) (interface{}, error) {
	vars := mux.Vars(httpRequest)
	bookID, err := pathUUID(vars, "bookId")
	if err != nil {
		return nil, err
	}
	jobID, err := pathUUID(vars, "jobId")
	if err != nil {
		return nil, err
	}
	return request{BookID: bookID, JobID: jobID}, nil
}

func decodeDraft(_ context.Context, httpRequest *http.Request) (interface{}, error) {
	vars := mux.Vars(httpRequest)
	bookID, err := pathUUID(vars, "bookId")
	if err != nil {
		return nil, err
	}
	jobID, err := pathUUID(vars, "jobId")
	if err != nil {
		return nil, err
	}
	draftID, err := pathUUID(vars, "draftId")
	if err != nil {
		return nil, err
	}
	var patch DraftPatchRequest
	decoder := json.NewDecoder(io.LimitReader(httpRequest.Body, 64*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&patch); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return request{BookID: bookID, JobID: jobID, DraftID: draftID, Patch: patch}, nil
}

func decodeConfirm(_ context.Context, httpRequest *http.Request) (interface{}, error) {
	vars := mux.Vars(httpRequest)
	bookID, err := pathUUID(vars, "bookId")
	if err != nil {
		return nil, err
	}
	jobID, err := pathUUID(vars, "jobId")
	if err != nil {
		return nil, err
	}
	value := request{BookID: bookID, JobID: jobID}
	body, err := io.ReadAll(io.LimitReader(httpRequest.Body, 64*1024+1))
	if err != nil || len(body) > 64*1024 {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	if strings.TrimSpace(string(body)) == "" {
		return value, nil
	}
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value.Confirm); err != nil {
		return nil, encode.NewFinanceError(encode.FinanceValidation, "请求 JSON 无效")
	}
	return value, nil
}

func pathUUID(vars map[string]string, key string) (string, error) {
	value := vars[key]
	if err := uuid.Validate(value); err != nil {
		return "", encode.NewFinanceError(encode.FinanceValidation, key+" 必须是有效 UUID")
	}
	return value, nil
}
