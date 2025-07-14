package configs

type EnumConfig struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type configRepository struct {
}

func NewRepository() *configRepository {
	return &configRepository{}
}
