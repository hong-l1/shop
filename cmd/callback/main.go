package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Mock 支付服务 :8001，和 order 服务 :8002 错开
	http.HandleFunc("/pay", func(w http.ResponseWriter, r *http.Request) {
		orderNo := r.URL.Query().Get("orderNo")
		notifyURL := r.URL.Query().Get("notifyUrl") // 回调地址由请求传入
		w.Header().Set("Content-Type", "text/html;charset=utf-8")
		fmt.Fprintf(w, `<html><body style="text-align:center;padding-top:80px;font-family:Arial">
<h2>模拟支付成功</h2><p>订单号: %s</p>
<script>setTimeout(function(){location.href="%s?order_no=%s&status=success"},1500)</script>
</body></html>`, orderNo, notifyURL, orderNo)
	})

	http.HandleFunc("/v1/order/pay-callback", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[回调] order_no=%s status=%s", r.URL.Query().Get("order_no"), r.URL.Query().Get("status"))
		w.Write([]byte("success"))
	})

	http.HandleFunc("/startOrder", func(w http.ResponseWriter, r *http.Request) {
		orderNo := r.URL.Query().Get("orderNo")
		notifyURL := r.URL.Query().Get("notifyUrl")
		payURL := fmt.Sprintf("http://localhost:8001/pay?orderNo=%s&notifyUrl=%s", orderNo, notifyURL)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"success":true,"msg":"success","code":200,"data":{"id":"mock123","payUrl":"%s"}}`, payURL)
	})

	fmt.Println("Mock支付: http://localhost:8001")
	log.Fatal(http.ListenAndServe(":8001", nil))
}
