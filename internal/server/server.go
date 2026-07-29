package server

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

type HTTPServer struct {
	port       int
	threadPool int
	router     *Router
	listener   net.Listener
	stopOnce   sync.Once
	shutdown   chan struct{}
}

func NewHTTPServer(port, threadPoolSize int) *HTTPServer {
	return &HTTPServer{
		port:       port,
		threadPool: threadPoolSize,
		router:     NewRouter(port),
		shutdown:   make(chan struct{}),
	}
}

func (server *HTTPServer) Start() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", server.port))
	if err != nil {
		return fmt.Errorf("HTTP server failed on port %d: %w", server.port, err)
	}
	server.listener = listener

	jobs := make(chan net.Conn)
	var workers sync.WaitGroup
	for index := 0; index < server.threadPool; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for conn := range jobs {
				HandleConnection(conn, server.router)
			}
		}()
	}

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalCh)
	go func() {
		<-signalCh
		server.Stop()
	}()

	fmt.Printf("HTTP server listening on port %d with %d worker threads\n", server.port, server.threadPool)

	for {
		conn, err := listener.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				break
			}
			if netErr, ok := err.(net.Error); ok && netErr.Temporary() {
				continue
			}
			close(jobs)
			workers.Wait()
			return fmt.Errorf("HTTP server failed on port %d: %w", server.port, err)
		}
		jobs <- conn
	}

	close(jobs)
	workers.Wait()
	return nil
}

func (server *HTTPServer) Stop() {
	server.stopOnce.Do(func() {
		if server.listener != nil {
			_ = server.listener.Close()
		}
		close(server.shutdown)
	})
}
