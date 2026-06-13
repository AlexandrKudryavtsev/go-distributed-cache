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

func (r *Ring) Owner(key string) (Node, bool) {
	if len(r.positions) == 0 {
		return Node{}, false
	}

	target := hashKey(key)

	idx := sort.Search(len(r.positions), func(i int) bool {
		return r.positions[i] >= target
	})
	if idx == len(r.positions) {
		idx = 0
	}

	targetHash := r.positions[idx]
	node, ok := r.nodeByPosition[targetHash]
	if !ok {
		return Node{}, false
	}

	return node, true
}
