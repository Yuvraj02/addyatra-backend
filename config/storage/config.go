package storage

// Config holds future object-storage connection settings.
// No client is constructed until media storage is required by a concrete feature.
type Config struct {
	Endpoint  string
	Bucket    string
	Region    string
	AccessKey string
	SecretKey string
	UseSSL    bool
}
