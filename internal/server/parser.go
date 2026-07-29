package server

import (
	"bufio"
	"bytes"
	"io"
	"strconv"
	"strings"
)

const (
	maxHeaderBytes = 16 * 1024
	maxBodyBytes   = 1024 * 1024
)

type BadRequestError struct {
	message string
}

func (err BadRequestError) Error() string {
	return err.message
}

func ParseRequest(reader *bufio.Reader) (HttpRequest, error) {
	headerBytes, err := readHeaders(reader)
	if err != nil {
		return HttpRequest{}, err
	}

	headerText := string(headerBytes)
	headerSection := strings.TrimSuffix(headerText, "\r\n\r\n")
	lines := strings.Split(headerSection, "\r\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return HttpRequest{}, BadRequestError{message: "Missing request line"}
	}

	requestParts := strings.Fields(strings.TrimSpace(lines[0]))
	if len(requestParts) != 3 {
		return HttpRequest{}, BadRequestError{message: "Invalid request line"}
	}

	headers := make([]Header, 0, len(lines)-1)
	for _, line := range lines[1:] {
		colonIndex := strings.IndexByte(line, ':')
		if colonIndex <= 0 {
			return HttpRequest{}, BadRequestError{message: "Invalid header line"}
		}
		name := strings.TrimSpace(line[:colonIndex])
		value := strings.TrimSpace(line[colonIndex+1:])
		headers = append(headers, Header{Name: name, Value: value})
	}

	contentLength, err := readContentLength(headers)
	if err != nil {
		return HttpRequest{}, err
	}

	bodyBytes := make([]byte, contentLength)
	if _, err := io.ReadFull(reader, bodyBytes); err != nil {
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return HttpRequest{}, BadRequestError{message: "Request body ended early"}
		}
		return HttpRequest{}, err
	}

	return HttpRequest{
		Method:      requestParts[0],
		Path:        requestParts[1],
		HTTPVersion: requestParts[2],
		Headers:     headers,
		Body:        string(bodyBytes),
	}, nil
}

func readHeaders(reader *bufio.Reader) ([]byte, error) {
	var buffer bytes.Buffer
	for {
		b, err := reader.ReadByte()
		if err != nil {
			if err == io.EOF {
				return nil, BadRequestError{message: "Request ended before headers completed"}
			}
			return nil, err
		}
		if err := buffer.WriteByte(b); err != nil {
			return nil, err
		}
		if buffer.Len() > maxHeaderBytes {
			return nil, BadRequestError{message: "Headers too large"}
		}
		data := buffer.Bytes()
		size := len(data)
		if size >= 4 && data[size-4] == '\r' && data[size-3] == '\n' && data[size-2] == '\r' && data[size-1] == '\n' {
			return append([]byte(nil), data...), nil
		}
	}
}

func readContentLength(headers []Header) (int, error) {
	value := headerValue(headers, "Content-Length")
	if strings.TrimSpace(value) == "" {
		return 0, nil
	}

	contentLength, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, BadRequestError{message: "Invalid Content-Length"}
	}
	if contentLength < 0 || contentLength > maxBodyBytes {
		return 0, BadRequestError{message: "Invalid body length"}
	}
	return contentLength, nil
}

func headerValue(headers []Header, name string) string {
	for _, header := range headers {
		if strings.EqualFold(header.Name, name) {
			return header.Value
		}
	}
	return ""
}
