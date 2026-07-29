package server

import "strings"

type Header struct {
	Name  string
	Value string
}

type HttpRequest struct {
	Method      string
	Path        string
	HTTPVersion string
	Headers     []Header
	Body        string
}

func (request HttpRequest) Header(name string) string {
	for _, header := range request.Headers {
		if strings.EqualFold(header.Name, name) {
			return header.Value
		}
	}
	return ""
}
