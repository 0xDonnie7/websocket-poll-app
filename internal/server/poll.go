package server

import "sync"

// poll state: options, vote counts, mutex for safety
type Poll struct {
	mu      sync.Mutex
	options []string
	votes   map[string]int
}

func NewPoll(options []string) *Poll {
	votes := make(map[string]int)
	for _, opt := range options {
		votes[opt] = 0
	}
	return &Poll{
		options: options,
		votes:   votes,
	}
}

func (p *Poll) AddVote(option string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, ok := p.votes[option]; !ok {
		return false
	}
	p.votes[option]++
	return true
}

func (p *Poll) Snapshot() map[string]int {
	p.mu.Lock()
	defer p.mu.Unlock()

	snapshot := make(map[string]int)
	for k, v := range p.votes {
		snapshot[k] = v
	}
	return snapshot
}
