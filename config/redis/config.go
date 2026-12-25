package redis

// Config holds future Redis connection settings.
// No client is constructed until Redis is required by a concrete feature.
type Config struct {
	URL      string
	Addr     string
	Password string
	DB       int
}
