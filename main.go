package main

import (
	"fmt"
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
	services := []Service{
		{
			Name: "user-service",
			Path: "/users",
			Replicas: []Replica{
				newSimpleReplica("http://localhost:8081"),
				newSimpleReplica("http://localhost:8082"),
			},
		},
		{
			Name: "payment-service",
			Path: "/payments",
			Replicas: []Replica{
				newSimpleReplica("http://localhost:9091"),
				newSimpleReplica("http://localhost:9092"),
			},
		},
	}

	lb := newLoadBalancer("9000", services)

	lb.checkAllReplicas()

	go lb.healthCheck()

	http.HandleFunc("/", lb.serveProxy)

	fmt.Printf("Load balancer listening on :%s\n", lb.port)

	handleErr(http.ListenAndServe(":"+lb.port, nil))
}
