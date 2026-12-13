package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
)

type Replica interface {
	Address() string
	IsAlive() bool
	Serve(rw http.ResponseWriter, req *http.Request)
}

type SimpleReplica struct {
	addr  string
	proxy *httputil.ReverseProxy
	alive bool
	mu    sync.RWMutex // protects the health status
}

type HealthChecker interface {
	HealthCheck()
}

func (s *SimpleReplica) Address() string {
	return s.addr
}

func (s *SimpleReplica) IsAlive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.alive
}

func (s *SimpleReplica) SetAlive(alive bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.alive = alive
}

func (s *SimpleReplica) HealthCheck() {
	var healthClient = &http.Client{
		Timeout: 2 * time.Second,
	}
	resp, err := healthClient.Get(s.addr + "/health")
	if err != nil {
		s.SetAlive(false)
		return
	}

	defer resp.Body.Close()
	s.SetAlive(resp.StatusCode == http.StatusOK)
}

func (s *SimpleReplica) Serve(rw http.ResponseWriter, req *http.Request) {
	s.proxy.ServeHTTP(rw, req)
}

func newSimpleReplica(addr string) *SimpleReplica {
	serverURL, err := url.Parse(addr)
	handleErr(err)

	proxy := httputil.NewSingleHostReverseProxy(serverURL)

	proxy.ErrorHandler = func(
		rw http.ResponseWriter,
		req *http.Request,
		err error,
	) {
		fmt.Printf("Proxy error for %s: %v\n", addr, err)
		http.Error(rw, "Backend unavailable", http.StatusBadGateway)
	}

	return &SimpleReplica{
		addr:  addr,
		proxy: proxy,
	}
}
