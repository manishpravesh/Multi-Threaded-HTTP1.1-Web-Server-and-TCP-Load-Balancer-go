package loadbalancer

import "fmt"

type Backend struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

func (backend Backend) Address() string {
	return fmt.Sprintf("%s:%d", backend.Host, backend.Port)
}
