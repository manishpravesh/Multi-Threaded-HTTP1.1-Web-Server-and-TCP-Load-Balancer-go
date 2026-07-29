package server

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"time"
)

const socketTimeout = 10 * time.Second

func HandleConnection(conn net.Conn, router *Router) {
	startTime := time.Now()
	response := HttpResponse{}
	method := "-"
	path := "-"

	defer func() {
		writeResponse(conn, response)
		_ = conn.Close()
		duration := time.Since(startTime).Milliseconds()
		status := response.StatusCode()
		if status == 0 {
			status = 500
		}
		fmt.Printf("%s %s -> %d (%d ms)\n", method, path, status, duration)
	}()

	if err := conn.SetReadDeadline(time.Now().Add(socketTimeout)); err != nil {
		response = InternalError()
		fmt.Printf("Request failed: %v\n", err)
		return
	}

	request, err := ParseRequest(bufio.NewReader(conn))
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			response = BadRequest("Request timed out")
			return
		}
		switch err.(type) {
		case BadRequestError:
			response = BadRequest(err.Error())
		default:
			response = InternalError()
			fmt.Printf("Request failed: %v\n", err)
		}
		return
	}

	method = request.Method
	path = request.Path
	response = router.Route(request)
}

func writeResponse(conn net.Conn, response HttpResponse) {
	if response.StatusCode() == 0 {
		return
	}
	if _, err := conn.Write(response.Bytes()); err != nil {
		fmt.Printf("Could not write response: %v\n", err)
	}
}
