package encode

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/pkg/errors"
)

type Response struct {
	Success         bool             `json:"success"`
	Code            int              `json:"code"`
	Data            interface{}      `json:"data,omitempty"`
	Error           error            `json:"-"`
	Message         string           `json:"message"`
	ErrorCode       string           `json:"errorCode,omitempty"`
	Retryable       bool             `json:"retryable,omitempty"`
	FieldViolations []FieldViolation `json:"fieldViolations,omitempty"`
	TraceId         string           `json:"traceId"`
	Stream          bool             `json:"-"`

	http.Header
}

func (r Response) StatusCode() int {
	if r.Code == 0 {
		return http.StatusOK
	}
	return r.Code
}

func (r Response) Headers() http.Header {
	return http.Header{"Content-Type": []string{"application/json"}}
}

type Failure interface {
	Failed() error
}

type Errorer interface {
	Error() error
}

func Error(_ context.Context, err error, w http.ResponseWriter) {
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = w.Write([]byte(err.Error()))
}

func JsonError(ctx context.Context, err error, w http.ResponseWriter) {
	headers, ok := ctx.Value("response-headers").(map[string]string)
	if ok {
		for k, v := range headers {
			w.Header().Set(k, v)
		}
	}

	var errDefined bool
	for k := range ResponseMessage {
		if strings.Contains(err.Error(), k.Error().Error()) {
			errDefined = true
			break
		}
	}

	if !errDefined {
		err = ErrSystem.Wrap(err)
	}
	if err == nil {
		err = errors.Wrap(err, ErrSystem.Error().Error())
	}
	traceId, _ := ctx.Value("traceId").(string)
	var code int
	code = ResponseMessage[ResStatus(strings.Split(err.Error(), ":")[0])]
	if code == 0 {
		code = 500
	}
	// 设置响应头中的 traceId
	w.Header().Set("X-Trace-Id", traceId)
	_ = kithttp.EncodeJSONResponse(ctx, w, map[string]interface{}{
		"message": err.Error(),
		"code":    code,
		"success": false,
		"traceId": traceId,
	})
}

func JsonResponse(ctx context.Context, w http.ResponseWriter, response interface{}) (err error) {
	if f, ok := response.(Failure); ok && f.Failed() != nil {
		JsonError(ctx, f.Failed(), w)
		return nil
	}

	traceId, _ := ctx.Value("traceId").(string)
	// 设置响应头中的 traceId
	w.Header().Set("X-Trace-Id", traceId)

	// 如果是 Response 类型，直接处理
	if resp, ok := response.(Response); ok {
		if resp.Error == nil {
			resp.Code = 200
			resp.Success = true
		} else {
			var code int
			code = ResponseMessage[ResStatus(strings.Split(resp.Error.Error(), ":")[0])]
			if code == 0 {
				code = 500
			}
			resp.Code = code
			resp.Message = resp.Error.Error()
		}
		resp.TraceId = traceId
		return kithttp.EncodeJSONResponse(ctx, w, resp)
	}

	// 对于其他类型的响应，包装成标准响应格式
	resp := Response{
		Success: true,
		Code:    200,
		Data:    response,
		TraceId: traceId,
	}
	return kithttp.EncodeJSONResponse(ctx, w, resp)
}

func OpenAIResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	traceId, _ := ctx.Value("traceId").(string)

	// 如果是 Response 类型，直接处理
	if resp, ok := response.(Response); ok {
		if resp.Error == nil {
			resp.Code = 200
			resp.Success = true
		} else {
			var code int
			code = ResponseMessage[ResStatus(strings.Split(resp.Error.Error(), ":")[0])]
			if code == 0 {
				code = 500
			}
			resp.Code = code
			resp.Message = resp.Error.Error()
		}
		resp.TraceId = traceId
		return kithttp.EncodeJSONResponse(ctx, w, resp)
	}

	// 对于其他类型的响应，包装成标准响应格式
	resp := Response{
		Success: true,
		Code:    200,
		Data:    response,
		TraceId: traceId,
	}
	return kithttp.EncodeJSONResponse(ctx, w, resp)
}

// OpenAIErrorResponse is the error response struct for OpenAI.
type OpenAIErrorResponse struct {
	// Message is the error message.
	Message string `json:"message,omitempty"`
	// Code is the error code.
	Code int `json:"code,omitempty"`
	// Object is the object type.
	Object string `json:"object,omitempty"`
}

func (r OpenAIErrorResponse) StatusCode() int {
	if r.Code == 0 {
		return http.StatusOK
	}
	if r.Code > 600 || r.Code == 501 {
		return http.StatusOK
	}
	return r.Code
}

func (r OpenAIErrorResponse) Headers() http.Header {
	return http.Header{"Content-Type": []string{"application/json"}}
}

// OpenAIErrorEncoder encodes the response as JSON to the response writer.
func OpenAIErrorEncoder(ctx context.Context, err error, w http.ResponseWriter) {
	_traceId, _ := ctx.Value("traceId").(string)
	w.Header().Set("TraceId", _traceId)
	w.Header().Set("X-Response-End", fmt.Sprintf("%d", time.Now().UnixNano()/1e6))
	if beginTime, ok := ctx.Value("X-Request-Start").(string); ok {
		_time, _ := strconv.Atoi(beginTime)
		w.Header().Set("X-Response-Time", time.Since(time.UnixMilli(int64(_time))).String())
	}
	_ = kithttp.EncodeJSONResponse(ctx, w, OpenAIErrorResponse{
		Message: err.Error(),
		Code:    400,
		Object:  "error",
	})
}

// DecodeJsonResponse decodes the response body into the data interface.
func DecodeJsonResponse(data interface{}) func(ctx context.Context, res *http.Response) (response interface{}, err error) {
	return func(ctx context.Context, res *http.Response) (response interface{}, err error) {
		if res.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(res.Body)
			return res, fmt.Errorf("http status code is %d, body %s", res.StatusCode, string(body))
		}
		if data == nil {
			return res, nil
		}
		if err = json.NewDecoder(res.Body).Decode(data); err != nil {
			return res, errors.Wrap(err, "json decode")
		}
		return res, nil
	}
}

// OpenAIJsonResponse encodes the response as JSON to the response writer.
func OpenAIJsonResponse(ctx context.Context, writer http.ResponseWriter, response interface{}) error {
	resp, ok := response.(Response)
	if !ok {
		writer.WriteHeader(http.StatusInternalServerError)
		return InvalidParams.Wrap(errors.New("invalid response type"))
	}
	if headerer, ok := response.(kithttp.Headerer); ok {
		for k, values := range headerer.Headers() {
			for _, v := range values {
				writer.Header().Add(k, v)
			}
		}
	}
	code := http.StatusOK
	if sc, ok := response.(kithttp.StatusCoder); ok {
		code = sc.StatusCode()
	}
	writer.WriteHeader(code)
	if code == http.StatusNoContent {
		return nil
	}
	writer.Header().Set("Content-Type", "application/json")
	b, _ := json.Marshal(resp.Data)
	_, _ = writer.Write(b)
	return nil
}
