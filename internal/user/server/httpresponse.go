package server

import (
	"encoding/json"
	ktp "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/http"
)

type httpResponse struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func responseEncode(w http.ResponseWriter, r *http.Request, v any) error {
	if v == nil {
		return nil
	}
	if rd, ok := v.(ktp.Redirector); ok {
		url, code := rd.Redirect()
		http.Redirect(w, r, url, code)
		return nil
	}
	codec, _ := ktp.CodecForRequest(r, "Accept")
	if codec == nil {
		resp := httpResponse{Code: 200, Msg: "success", Data: v}
		data, err := json.Marshal(resp)
		if err != nil {
			return err
		}
		w.Header().Set("Content-Type", "application/json")
		_, err = w.Write(data)
		return err
	}
	resp := httpResponse{Code: 200, Msg: "success", Data: v}
	data, err := codec.Marshal(resp)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/"+codec.Name())
	_, err = w.Write(data)
	return err
}
// grpcToHTTP maps gRPC status codes to HTTP status codes.
func grpcToHTTP(grpcCode codes.Code) int {
	switch grpcCode {
	case codes.OK:
		return http.StatusOK
	case codes.Canceled:
		return 499 // Client Closed Request
	case codes.Unknown:
		return http.StatusInternalServerError
	case codes.InvalidArgument:
		return http.StatusBadRequest
	case codes.DeadlineExceeded:
		return http.StatusGatewayTimeout
	case codes.NotFound:
		return http.StatusNotFound
	case codes.AlreadyExists:
		return http.StatusConflict
	case codes.PermissionDenied:
		return http.StatusForbidden
	case codes.ResourceExhausted:
		return http.StatusTooManyRequests
	case codes.FailedPrecondition:
		return http.StatusBadRequest
	case codes.Aborted:
		return http.StatusConflict
	case codes.OutOfRange:
		return http.StatusBadRequest
	case codes.Unimplemented:
		return http.StatusNotImplemented
	case codes.Internal:
		return http.StatusInternalServerError
	case codes.Unavailable:
		return http.StatusServiceUnavailable
	case codes.DataLoss:
		return http.StatusInternalServerError
	case codes.Unauthenticated:
		return http.StatusUnauthorized
	default:
		return http.StatusInternalServerError
	}
}

func errEncode(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		return
	}
	grpcCode := status.Code(err)
	errresp := httpResponse{}
	if grpcCode != codes.Unknown {
		errresp.Code = int(grpcCode)
		errresp.Msg = err.Error()
	} else {
		errresp.Code = int(codes.Internal)
		errresp.Msg = err.Error()
	}
	httpStatus := grpcToHTTP(grpcCode)
	codec, _ := ktp.CodecForRequest(r, "Accept")
	if codec == nil {
		body, err := json.Marshal(errresp)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(httpStatus)
		_, _ = w.Write(body)
		return
	}
	body, err := codec.Marshal(errresp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/"+(codec.Name()))
	w.WriteHeader(httpStatus)
	_, _ = w.Write(body)
}
