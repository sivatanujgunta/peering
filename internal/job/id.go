package job

import (
	"math/rand"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
)

var (
	entropy     = ulid.Monotonic(rand.New(rand.NewSource(time.Now().UnixNano())), 0) //nolint:gosec // ULID entropy doesn't need crypto rand
	entropyOnce sync.Mutex
)

// NewID generates a new ULID string for use as a job identifier.
func NewID() string {
	entropyOnce.Lock()
	defer entropyOnce.Unlock()
	return ulid.MustNew(ulid.Timestamp(time.Now()), entropy).String()
}
