package main

import (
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
	client  *http.Client
	current int
	mu      sync.RWMutex
	// Read/Write Mutual Exclusive: Any amount of reads on nodes concurrently
	// Read/Write Mutual Exclusive: Only 1 write on node at once
}
