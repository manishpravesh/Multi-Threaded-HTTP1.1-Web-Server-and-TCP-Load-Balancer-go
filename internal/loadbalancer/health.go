package loadbalancer

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

type HealthChecker struct {
	registry *BackendRegistry
	timeout  time.Duration
}

func NewHealthChecker(registry *BackendRegistry, timeoutSeconds int) *HealthChecker {
	return &HealthChecker{registry: registry, timeout: time.Duration(timeoutSeconds) * time.Second}
}

func (checker *HealthChecker) Run() {
	for _, backend := range checker.registry.AllBackends() {
		if checker.isHealthy(backend) {
			checker.registry.MarkUp(backend)
		} else {
			checker.registry.MarkDown(backend)
		}
	}
}

func (checker *HealthChecker) isHealthy(backend Backend) bool {
	conn, err := net.DialTimeout("tcp", backend.Address(), checker.timeout)
	if err != nil {
		return false
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(checker.timeout)); err != nil {
		return false
	}

	request := fmt.Sprintf("GET /health HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", backend.Address())
	if _, err := conn.Write([]byte(request)); err != nil {
		return false
	}

	reader := bufio.NewReader(conn)
	statusLine, err := reader.ReadString('\n')
	if err != nil {
		return false
	}
	return len(statusLine) >= len("HTTP/1.1 200") && statusLine[:len("HTTP/1.1 200")] == "HTTP/1.1 200"
}
