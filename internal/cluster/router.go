package cluster

type Router struct {
	healthChecker *HealthChecker
	virtualNodes  int
}

func NewRouter(checker *HealthChecker, virtualNodes int) *Router {
	return &Router{
		healthChecker: checker,
		virtualNodes:  virtualNodes,
	}
}

func (r *Router) Owner(key string) (Node, bool) {
	aliveNodes := r.healthChecker.AliveNodes()
	ring := NewRing(aliveNodes, r.virtualNodes)

	return ring.Owner(key)
}
