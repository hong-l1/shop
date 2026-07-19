package server

import (
	"encoding/json"
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type httpResponse struct{ Code int `json:"code"`; Msg string `json:"msg"`; Data interface{} `json:"data"` }

func responseEncode(w http.ResponseWriter, r *http.Request, v any) error {
	if v == nil { return nil }
	data, _ := json.Marshal(httpResponse{Code: 200, Msg: "success", Data: v})
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
	return nil
}
func errEncode(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil { return }
	code := status.Code(err)
	resp := httpResponse{Code: int(code), Msg: err.Error()}
	if code == codes.Unknown { resp.Code = 500; resp.Msg = "系统错误" }
	body, _ := json.Marshal(resp)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.Code)
	_, _ = w.Write(body)
}
