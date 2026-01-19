package cache

import "go-exercise/internal/models"

// Cache defines the interface for cache implementations.
// Both MemoryCache and RedisCache implement this interface.
type Cache interface {
	// Get retrieves a value for the given pair.
	// Returns the value and true if found and not expired, false otherwise.
	Get(p models.Pair) (float64, bool)

	// Set stores a value for the given pair with TTL-based expiration.
	Set(p models.Pair, v float64)
}
