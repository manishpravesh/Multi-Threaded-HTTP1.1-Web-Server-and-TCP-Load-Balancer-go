package server

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Router struct {
	port int
}

func NewRouter(port int) *Router {
	return &Router{port: port}
}

func (router *Router) Route(request HttpRequest) HttpResponse {
	method := strings.ToUpper(request.Method)
	path := request.Path

	if method == "GET" && path == "/" {
		return OkText(fmt.Sprintf("Welcome to my HTTP server on port %d", router.port))
	}

	if method == "GET" && path == "/health" {
		body := fmt.Sprintf("{\"status\":\"ok\",\"port\":%d,\"timestamp\":\"%s\"}", router.port, time.Now().UTC().Format(time.RFC3339Nano))
		return OkJSON(body)
	}

	if method == "GET" && path == "/echo" {
		return OkJSON(headersToJSON(request.Headers))
	}

	if method == "POST" && path == "/echo" {
		return OkText(request.Body)
	}

	return NotFound()
}

func headersToJSON(headers []Header) string {
	type item struct {
		nameLower string
		name      string
		value     string
	}

	items := make(map[string]item, len(headers))
	for _, header := range headers {
		key := strings.ToLower(header.Name)
		if existing, ok := items[key]; ok {
			existing.value = header.Value
			items[key] = existing
			continue
		}
		items[key] = item{nameLower: key, name: header.Name, value: header.Value}
	}

	ordered := make([]item, 0, len(items))
	for _, value := range items {
		ordered = append(ordered, value)
	}
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].nameLower < ordered[j].nameLower
	})

	var builder strings.Builder
	builder.WriteByte('{')
	for index, header := range ordered {
		if index > 0 {
			builder.WriteByte(',')
		}
		builder.WriteByte('"')
		builder.WriteString(escapeJSON(header.name))
		builder.WriteString("\":\"")
		builder.WriteString(escapeJSON(header.value))
		builder.WriteByte('"')
	}
	builder.WriteByte('}')
	return builder.String()
}

func escapeJSON(value string) string {
	value = strings.ReplaceAll(value, "\\", "\\\\")
	value = strings.ReplaceAll(value, "\"", "\\\"")
	value = strings.ReplaceAll(value, "\n", `\n`)
	value = strings.ReplaceAll(value, "\r", `\r`)
	value = strings.ReplaceAll(value, "\t", `\t`)
	return value
}
