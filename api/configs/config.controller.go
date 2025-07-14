package configs

type Config struct {
	repo *configRepository
}

func New(repo *configRepository) *Config {
	return &Config{
		repo: repo,
	}
}

// configHolder is a helper struct to hold the data
// it's mainly used to wrap the data in a json response object
type configHolder struct {
	Data any `json:"data"`
}
