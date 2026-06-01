package indicator

import (
	"fmt"
	"sort"
	"sync"
)

// Factory constructs a fresh Indicator instance. Stateless indicators
// can return the same value every time.
type Factory func() (Indicator, error)

var (
	regMu    sync.RWMutex
	registry = map[string]Factory{}
)

// Register adds an Indicator factory under name. Panics on duplicate
// registration to surface programmer errors loudly during init().
func Register(name string, f Factory) {
	regMu.Lock()
	defer regMu.Unlock()
	if _, ok := registry[name]; ok {
		panic(fmt.Sprintf("indicator: %q already registered", name))
	}
	registry[name] = f
}

// Get returns the Factory for name, or false if not registered.
func Get(name string) (Factory, bool) {
	regMu.RLock()
	defer regMu.RUnlock()
	f, ok := registry[name]
	return f, ok
}

// Names returns the sorted list of registered indicator names.
func Names() []string {
	regMu.RLock()
	defer regMu.RUnlock()
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
