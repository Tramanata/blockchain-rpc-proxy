package main

import (
	"errors"
	"net/http"
	"sync"
	"time"
)

type Node struct {
	URL         string
	Healthy     bool
	BlockNumber uint64
	Latency     time.Duration
}

type NodePool struct {
	nodes   []*Node
	cache   *Cache
	client  *http.Client
	current int
	mu      sync.RWMutex
	// Read/Write Mutual Exclusive: Any amount of reads on nodes concurrently
	// Read/Write Mutual Exclusive: Only 1 write on node at once

}

// Constructor for New Node Pool
func NewNodePool(urls []string, timeout time.Duration) *NodePool {
	nodes := make([]*Node, 0, len(urls))

	for _, u := range urls { //Initializing node list
		nodes = append(nodes, &Node{URL: u, Healthy: true}) //Go's Zero Values BlockNumber and Latency equal 0
	}

	return &NodePool{nodes: nodes, cache: &Cache{}, client: &http.Client{Timeout: timeout}}
}

// Round-Robin Method for Next Healthy Node
func (p *NodePool) NextHealthyNode() (*Node, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	count := 1
	for count <= len(p.nodes) {
		if p.current >= len(p.nodes) {
			p.current = 0
		}
		temp := p.current
		if p.nodes[temp].Healthy {
			p.current++
			return p.nodes[temp], nil
		}
		p.current++
		count++
	}
	return nil, errors.New("No healthy nodes found")
}
