package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
)

const healthCheckTimeout = 3 * time.Second

var healthCheckClient = &http.Client{Timeout: healthCheckTimeout}

type Server interface {
	Address() string
	IsAlive() bool
	HealthCheck()
	Serve(http.ResponseWriter, *http.Request)
}

type SimpleServer struct {
	addr           string
	healthCheckURL string
	expectedStatus int
	proxy          *httputil.ReverseProxy
	alive          bool
	mu             sync.RWMutex
}

func newSimpleServer(config BackendConfig) (*SimpleServer, error) {
	serverURL, err := parseHTTPURL(config.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid backend URL %q: %w", config.URL, err)
	}
	if _, err := parseHTTPURL(config.HealthCheckURL); err != nil {
		return nil, fmt.Errorf("invalid health-check URL %q: %w", config.HealthCheckURL, err)
	}

	return &SimpleServer{
		addr:           config.URL,
		healthCheckURL: config.HealthCheckURL,
		expectedStatus: config.ExpectedStatus,
		proxy:          httputil.NewSingleHostReverseProxy(serverURL),
	}, nil
}

func parseHTTPURL(raw string) (*url.URL, error) {
	parsedURL, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return nil, fmt.Errorf("URL must be an absolute http or https URL")
	}
	return parsedURL, nil
}

func (s *SimpleServer) Address() string {
	return s.addr
}

func (s *SimpleServer) IsAlive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.alive
}

func (s *SimpleServer) setAlive(alive bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.alive = alive
}

func (s *SimpleServer) HealthCheck() {
	resp, err := healthCheckClient.Get(s.healthCheckURL)
	if err != nil {
		s.setAlive(false)
		return
	}
	defer resp.Body.Close()

	s.setAlive(resp.StatusCode == s.expectedStatus)
}

func (s *SimpleServer) Serve(rw http.ResponseWriter, req *http.Request) {
	s.proxy.ServeHTTP(rw, req)
}
