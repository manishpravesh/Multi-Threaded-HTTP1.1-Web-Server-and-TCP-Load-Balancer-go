package server

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type HttpResponse struct {
	statusCode  int
	statusText  string
	contentType string
	body        []byte
}

func OkText(body string) HttpResponse {
	return newResponse(200, "OK", "text/plain; charset=utf-8", body)
}

func OkJSON(body string) HttpResponse {
	return newResponse(200, "OK", "application/json; charset=utf-8", body)
}

func NotFound() HttpResponse {
	return newResponse(404, "Not Found", "text/plain; charset=utf-8", "404 Not Found")
}

func BadRequest(message string) HttpResponse {
	return newResponse(400, "Bad Request", "text/plain; charset=utf-8", message)
}

func InternalError() HttpResponse {
	return newResponse(500, "Internal Server Error", "text/plain; charset=utf-8", "500 Internal Server Error")
}

func (response HttpResponse) StatusCode() int {
	return response.statusCode
}

func (response HttpResponse) Bytes() []byte {
	headers := []string{
		"Date: " + time.Now().UTC().Format(http.TimeFormat),
		"Content-Type: " + response.contentType,
		"Content-Length: " + strconv.Itoa(len(response.body)),
		"Connection: close",
	}

	var builder strings.Builder
	builder.Grow(64 + len(response.body))
	fmt.Fprintf(&builder, "HTTP/1.1 %d %s\r\n", response.statusCode, response.statusText)
	for _, header := range headers {
		builder.WriteString(header)
		builder.WriteString("\r\n")
	}
	builder.WriteString("\r\n")
	builder.Write(response.body)
	return []byte(builder.String())
}

func newResponse(statusCode int, statusText, contentType, body string) HttpResponse {
	return HttpResponse{
		statusCode:  statusCode,
		statusText:  statusText,
		contentType: contentType,
		body:        []byte(body),
	}
}
