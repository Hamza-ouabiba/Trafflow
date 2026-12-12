package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type LoadBalancer struct {
	roundRobinCount int
	servers         []Server
	healthInterval  time.Duration
	mu              sync.Mutex
}

func newLoadBalancer(servers []Server, healthInterval time.Duration) *LoadBalancer {
	return &LoadBalancer{
		servers:        servers,
		healthInterval: healthInterval,
	}
}

func (lb *LoadBalancer) healthCheck() {
	for {
		for _, server := range lb.servers {
			server.HealthCheck()
		}
		time.Sleep(lb.healthInterval)
	}
}

func (lb *LoadBalancer) getNextAvailableServer() Server {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	totalServers := len(lb.servers)
	if totalServers == 0 {
		return nil
	}

	for i := 0; i < totalServers; i++ {
		server := lb.servers[lb.roundRobinCount%totalServers]
		lb.roundRobinCount++
		if server.IsAlive() {
			return server
		}
	}
	return nil
}

func (lb *LoadBalancer) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	server := lb.getNextAvailableServer()
	if server == nil {
		http.Error(rw, "No available servers", http.StatusServiceUnavailable)
		return
	}

	fmt.Printf("Forwarding request to address: %q\n", server.Address())
	server.Serve(rw, req)
}
