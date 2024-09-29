package database

import (
	"github.com/spf13/viper"
)

const prefix = "hunting_incidents_db"

var (
	v *viper.Viper
)

const (
	DBHost     = "host"
	DBPort     = "port"
	DBUser     = "user"
	DBPassword = "password"
	DBDatabase = "database"
	DBSSLMode  = "sslmode"
)

func init() {
	v = viper.New()
	v.SetEnvPrefix(prefix)
	v.AutomaticEnv()
	v.SetDefault(DBHost, "localhost")
	v.SetDefault(DBPort, 5432)
	v.SetDefault(DBUser, "postgres")
	v.SetDefault(DBPassword, "password")
	v.SetDefault(DBDatabase, "postgres")
	v.SetDefault(DBSSLMode, "disable")
}
