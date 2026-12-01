package middleware

import (
	"belajar-golang-restfull-api/helper"
	"belajar-golang-restfull-api/model/web"
	"net/http"
)

type Middleware struct {
	Handler http.Handler
}

func NewMiddleware(handler http.Handler) *Middleware {
	return &Middleware{Handler: handler}
}

// ServeHTTP implements [http.Handler].
func (m *Middleware) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if "RAHASIA" == request.Header.Get("X-API-Key") {
		m.Handler.ServeHTTP(writer, request)
	} else {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusUnauthorized)

		webResponse := web.WebResponse{
			Code:   http.StatusUnauthorized,
			Status: "UNAUTHORIZED",
		}
		helper.WriteToResponseBody(writer, webResponse)
	}
}
