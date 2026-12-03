package hub

import (
	"sync"
)

type PriceState struct {
	Symbol string  `json:"symbol"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Time   int64   `json:"time"`
}

type PriceStore struct {
	prices map[string]PriceState
	mu     sync.RWMutex
}

var GlobalPriceStore = &PriceStore{
	prices: make(map[string]PriceState),
}

func (ps *PriceStore) Update(symbol string, p PriceState) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	ps.prices[symbol] = p
}

func (ps *PriceStore) Get(symbol string) (PriceState, bool) {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	p, ok := ps.prices[symbol]
	return p, ok
}
