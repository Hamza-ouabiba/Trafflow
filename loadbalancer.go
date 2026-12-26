package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

type LoadBalancer struct {
	port     string
	services []Service
	strategy string
}

func (lb *LoadBalancer) getService(path string) *Service {
	for i := range lb.services {
		service := &lb.services[i]

		if path == service.Path || strings.HasPrefix(path, service.Path+"/") {
			return service
		}
	}

	return nil
}

func (lb *LoadBalancer) checkAllReplicas() {
	for i := range lb.services {
		service := &lb.services[i]

		for _, replica := range service.Replicas {
			if checker, ok := replica.(HealthChecker); ok {
				checker.HealthCheck()
			}
		}
	}
}

func (lb *LoadBalancer) healthCheck() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		lb.checkAllReplicas()
		<-ticker.C
	}
}

func newLoadBalancer(config *Config) *LoadBalancer {
	var services []Service

	for _, service := range config.Services {
		var replicas []Replica
		for _, address := range service.Replicas {
			replicas = append(replicas, newSimpleReplica(address))
		}

		services = append(services, Service{
			Name:     service.Name,
			Path:     service.Path,
			Replicas: replicas,
		})
	}
	return &LoadBalancer{
		port:     config.Port,
		services: services,
		strategy: config.Strategy,
	}
}

func (lb *LoadBalancer) serveProxy(rw http.ResponseWriter, req *http.Request) {
	service := lb.getService(req.URL.Path)
	if service == nil {
		http.Error(rw, "Service not found", http.StatusNotFound)
		return
	}

	targetReplica := service.getNextAvailableReplica(lb)
	if targetReplica == nil {
		http.Error(rw, "No available replicas", http.StatusServiceUnavailable)
		return
	}

	fmt.Printf(
		"Service: %s | Forwarding to: %s\n",
		service.Name,
		targetReplica.Address(),
	)

	targetReplica.Serve(rw, req)
}
