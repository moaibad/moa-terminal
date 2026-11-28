package providers

import (
	"sync"
	"time"

	"moa/proto"
)

// StandardEfforts are the levels claude and agy take for --effort.
var StandardEfforts = []string{"low", "medium", "high", "xhigh", "max"}

// ModelCache keeps a model listing for a while: listing runs the agent's CLI
// (a few seconds), and the list rarely changes.
type ModelCache struct {
	mu   sync.Mutex
	at   time.Time
	list []proto.ModelOption
}

func (c *ModelCache) Get(ttl time.Duration, load func() ([]proto.ModelOption, error)) ([]proto.ModelOption, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.list != nil && time.Since(c.at) < ttl {
		return c.list, nil
	}
	list, err := load()
	if err != nil {
		return nil, err
	}
	c.list, c.at = list, time.Now()
	return list, nil
}
