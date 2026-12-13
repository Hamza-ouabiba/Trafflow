package main

import "sync"

/* This type of config that will be parsed
strategy: "RoundRobin"
services:
	- name: "Test service"
		replicas:
			- "localhost:8081"
			- "localhost:8082"
*/

// creating a Serice which will holds the applications that we will be testing
type Service struct {
	Name            string
	Path            string
	Replicas        []Replica
	roundRobinCount int
	mu              sync.Mutex
}

func (s *Service) getNextAvailableReplica() Replica {
	s.mu.Lock()
	defer s.mu.Unlock()

	totalReplicas := len(s.Replicas)
	if totalReplicas == 0 {
		return nil
	}

	for i := 0; i < totalReplicas; i++ {
		replica := s.Replicas[s.roundRobinCount%totalReplicas]
		s.roundRobinCount++

		if replica.IsAlive() {
			return replica
		}
	}
	return nil
}
