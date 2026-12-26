package main

import "sync"

// creating a Serice which will holds the applications that we will be testing
type Service struct {
	Name            string
	Path            string
	Replicas        []Replica
	roundRobinCount int
	mu              sync.Mutex
}

// This is used to track round robin strategy we could use different one ?
func (s *Service) getNextAvailableReplica(lb *LoadBalancer) Replica {
	s.mu.Lock()
	defer s.mu.Unlock()

	totalReplicas := len(s.Replicas)
	if totalReplicas == 0 {
		return nil
	}

	// This is where we call algos :
	switch lb.strategy {
	case "RoundRobin":
		RoundRobin(totalReplicas, s)
	case "RoundRobinWeighted":
		WeightedRoundRobin(totalReplicas)
	}
	return nil
}
