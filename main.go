package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func handleErr(err error) {
	if err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}
}

func main() {
	config, err := parseConfig("config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	switch config.Strategy {
	case "RoundRobin":
	default:
		log.Fatalf("unsupported strategy %q", config.Strategy)
	}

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

	lb := newLoadBalancer(config.Port, services)

	lb.checkAllReplicas()

	go lb.healthCheck()

	http.HandleFunc("/", lb.serveProxy)

	fmt.Printf("Load balancer listening on :%s\n", lb.port)

	handleErr(http.ListenAndServe(":"+lb.port, nil))
}
