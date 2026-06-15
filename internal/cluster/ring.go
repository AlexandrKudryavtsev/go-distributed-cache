package cluster

import (
	"hash/fnv"
	"sort"
	"strconv"
)

type Ring struct {
	positions      []uint64
	nodeByPosition map[uint64]Node
}

func hashKey(key string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(key))

	return h.Sum64()
}

func NewRing(nodes []Node, virtualNodes int) *Ring {
	if virtualNodes < 1 {
		virtualNodes = 1
	}
	n := len(nodes) * virtualNodes

	positions := make([]uint64, 0, n)
	nodeByPosition := make(map[uint64]Node, n)

	for _, node := range nodes {
		for i := 0; i < virtualNodes; i++ {
			nodeHash := hashKey(node.Name + "#" + strconv.Itoa(i))

			positions = append(positions, nodeHash)
			nodeByPosition[nodeHash] = node
		}
	}

	sort.Slice(positions, func(i, j int) bool {
		return positions[i] < positions[j]
	})

	return &Ring{
		positions:      positions,
		nodeByPosition: nodeByPosition,
	}
}

func (r *Ring) Owners(key string, replicationFactor int) ([]Node, bool) {
	if len(r.positions) == 0 {
		return []Node{}, false
	}
	if replicationFactor < 1 {
		replicationFactor = 1
	}

	nodes := make([]Node, 0, replicationFactor)
	target := hashKey(key)

	idx := sort.Search(len(r.positions), func(i int) bool {
		return r.positions[i] >= target
	})
	if idx == len(r.positions) {
		idx = 0
	}

	seen := make(map[string]struct{}, replicationFactor)

	for step := 0; step < len(r.positions); step++ {
		pos := r.positions[(idx+step)%len(r.positions)]
		node := r.nodeByPosition[pos]

		if _, ok := seen[node.Name]; ok {
			continue
		}

		nodes = append(nodes, node)
		seen[node.Name] = struct{}{}

		if len(nodes) == replicationFactor {
			break
		}
	}

	return nodes, true
}
