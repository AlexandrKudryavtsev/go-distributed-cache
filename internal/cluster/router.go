package cluster

type Router struct {
	healthChecker     *HealthChecker
	virtualNodes      int
	replicationFactor int
}

func NewRouter(checker *HealthChecker, virtualNodes int, replicationFactor int) *Router {
	return &Router{
		healthChecker:     checker,
		virtualNodes:      virtualNodes,
		replicationFactor: replicationFactor,
	}
}

func (r *Router) Owners(key string) ([]Node, bool) {
	aliveNodes := r.healthChecker.AliveNodes()
	ring := NewRing(aliveNodes, r.virtualNodes)

	return ring.Owners(key, r.replicationFactor)
}
