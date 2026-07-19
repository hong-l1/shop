package server

import (
	"encoding/json"
	"net/http"

	ktp "github.com/go-kratos/kratos/v3/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

func errEncode(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		return
	}
	code := status.Code(err)
	errresp := httpResponse{}
	if code != codes.Unknown {
		errresp.Code = int(code)
		errresp.Msg = err.Error()
	} else {
		errresp.Code = http.StatusInternalServerError
		errresp.Msg = "系统错误"
	}
	codec, _ := ktp.CodecForRequest(r, "Accept")
	if codec == nil {
		body, err := json.Marshal(errresp)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(errresp.Code)
		_, _ = w.Write(body)
		return
	}
	body, err := codec.Marshal(errresp)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application"+(codec.Name()))
	w.WriteHeader(errresp.Code)
	_, _ = w.Write(body)
}
