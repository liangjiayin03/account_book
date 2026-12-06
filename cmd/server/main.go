package main

import (
	"account_book/handler"
	"net/http"
)

func main() {
	handler := handler.NewBillHandler()
	mux := http.NewServeMux()

	mux.HandleFunc("GET /account", handler.ListBill)
	mux.HandleFunc("POST /account", handler.AddBill)
	mux.HandleFunc("PUT /account/{id}", handler.UpdateBill)
	mux.HandleFunc("DELETE /account/{id}", handler.DeleteBill)
	mux.HandleFunc("GET /stats", handler.GetStats)

	// 托管静态网页
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("GET /", fs)

	println("记账服务启动：http://127.0.0.1:8080")
	http.ListenAndServe(":8080", mux)
}
