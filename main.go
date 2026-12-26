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

	lb := newLoadBalancer(config)

	lb.checkAllReplicas()

	go lb.healthCheck()

	http.HandleFunc("/", lb.serveProxy)

	fmt.Printf("Load balancer listening on :%s\n", lb.port)

	handleErr(http.ListenAndServe(":"+lb.port, nil))
}
