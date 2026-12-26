package main

import "fmt"

// Round robin algo
func RoundRobin(totalReplicas int, s *Service) Replica {
	fmt.Print("We are using here round robin only")
	for i := 0; i < totalReplicas; i++ {
		replica := s.Replicas[s.roundRobinCount%totalReplicas]
		s.roundRobinCount++

		if replica.IsAlive() {
			return replica
		}
	}

	return nil
}

func WeightedRoundRobin(totalReplicas int) {
	fmt.Print("This is the weighted round robin strategy")
}
