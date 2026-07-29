package loadbalancer

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type LoadBalancer struct {
	port         int
	config       *Config
	registry     *BackendRegistry
	listener     net.Listener
	stopOnce     sync.Once
	cancelHealth context.CancelFunc
}

func NewLoadBalancer(port int, config *Config) *LoadBalancer {
	return &LoadBalancer{
		port:     port,
		config:   config,
		registry: NewBackendRegistry(config.Backends),
	}
}

func (loadBalancer *LoadBalancer) Start() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", loadBalancer.port))
	if err != nil {
		return fmt.Errorf("load balancer failed on port %d: %w", loadBalancer.port, err)
	}
	loadBalancer.listener = listener

	jobs := make(chan net.Conn)
	var workers sync.WaitGroup
	for index := 0; index < loadBalancer.config.ThreadPoolSize; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for conn := range jobs {
				NewProxyHandler(conn, loadBalancer.registry).Run()
			}
		}()
	}

	ctx, cancel := context.WithCancel(context.Background())
	loadBalancer.cancelHealth = cancel
	go loadBalancer.runHealthChecks(ctx)

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signalCh)
	go func() {
		<-signalCh
		loadBalancer.Stop()
	}()

	fmt.Printf("Load balancer listening on port %d\n", loadBalancer.port)
	fmt.Printf("Configured backends: %v\n", loadBalancer.config.Backends)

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
			return fmt.Errorf("load balancer failed on port %d: %w", loadBalancer.port, err)
		}
		jobs <- conn
	}

	close(jobs)
	workers.Wait()
	return nil
}

func (loadBalancer *LoadBalancer) Stop() {
	loadBalancer.stopOnce.Do(func() {
		if loadBalancer.cancelHealth != nil {
			loadBalancer.cancelHealth()
		}
		if loadBalancer.listener != nil {
			_ = loadBalancer.listener.Close()
		}
	})
}

func (loadBalancer *LoadBalancer) runHealthChecks(ctx context.Context) {
	checker := NewHealthChecker(loadBalancer.registry, loadBalancer.config.HealthCheckTimeoutSeconds)
	ticker := time.NewTicker(time.Duration(loadBalancer.config.HealthCheckIntervalSeconds) * time.Second)
	defer ticker.Stop()

	checker.Run()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			checker.Run()
		}
	}
}
