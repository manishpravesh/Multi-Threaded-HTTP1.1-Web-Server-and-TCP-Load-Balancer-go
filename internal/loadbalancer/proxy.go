package loadbalancer

import (
	"fmt"
	"net"
	"sync"
	"time"
)

const (
	connectTimeout = 2 * time.Second
	bufferSize     = 8 * 1024
)

type ProxyHandler struct {
	client   net.Conn
	registry *BackendRegistry
}

func NewProxyHandler(client net.Conn, registry *BackendRegistry) *ProxyHandler {
	return &ProxyHandler{client: client, registry: registry}
}

func (handler *ProxyHandler) Run() {
	startTime := time.Now()
	backend, err := handler.registry.GetNextBackend()
	if err != nil {
		handler.writeServiceUnavailable()
		fmt.Printf("Proxied request to none (%d ms)\n", time.Since(startTime).Milliseconds())
		return
	}

	backendConn, err := net.DialTimeout("tcp", backend.Address(), connectTimeout)
	if err != nil {
		fmt.Printf("Proxy failed: %v\n", err)
		_ = handler.client.Close()
		fmt.Printf("Proxied request to %s (%d ms)\n", backend.Address(), time.Since(startTime).Milliseconds())
		return
	}

	var once sync.Once
	closeBoth := func() {
		once.Do(func() {
			_ = handler.client.Close()
			_ = backendConn.Close()
		})
	}

	var wait sync.WaitGroup
	wait.Add(2)
	go func() {
		defer wait.Done()
		handler.copyStream(backendConn, handler.client)
		closeWrite(backendConn)
		closeBoth()
	}()
	go func() {
		defer wait.Done()
		handler.copyStream(handler.client, backendConn)
		closeWrite(handler.client)
		closeBoth()
	}()

	wait.Wait()
	closeBoth()
	fmt.Printf("Proxied request to %s (%d ms)\n", backend.Address(), time.Since(startTime).Milliseconds())
}

func (handler *ProxyHandler) copyStream(destination net.Conn, source net.Conn) {
	buffer := make([]byte, bufferSize)
	for {
		bytesRead, err := source.Read(buffer)
		if bytesRead > 0 {
			if _, writeErr := destination.Write(buffer[:bytesRead]); writeErr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

func (handler *ProxyHandler) writeServiceUnavailable() {
	body := "503 Service Unavailable"
	response := fmt.Sprintf("HTTP/1.1 503 Service Unavailable\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", len(body), body)
	if _, err := handler.client.Write([]byte(response)); err != nil {
		fmt.Printf("Could not write 503 response: %v\n", err)
	}
	_ = handler.client.Close()
}

func closeWrite(conn net.Conn) {
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		_ = tcpConn.CloseWrite()
	}
}
