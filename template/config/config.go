package config

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/spf13/viper"
)
type serverConfig struct{
	Port string
	RunMode string
}
type loggerConfig struct{
	FilePath string
	Encoding string
	Level string
	Logger string
}
type postgresConfig struct{
	Host string
	Port string
	User string
	Password string
	DbName string
	SSLMode string
	MaxIdleConns int
	MaxOpenConns int
	ConnMaxLifetime time.Duration
}
type redisConfig struct{
	Host string
	Port string
	Password string
	Db string
 	DialTimeout time.Duration 
  	ReadTimeout time.Duration
	WriteTimeout time.Duration 
  	PoolSize int 
  	PoolTimeOut time.Duration 
	IdleTimeout time.Duration
  	IdleCheckFrequency time.Duration
}
type corsConfig struct{
	AllowOrigin string
}

type Config struct{
	Server serverConfig
	Logger loggerConfig
	Postgres postgresConfig
	Redis redisConfig
	Cors corsConfig
}

func GetConfig() *Config{
	cfgPath:= getConfigPath(os.Getenv("APP_ENV"))
	v, err:= loadConfig(cfgPath, "yml")
	if err != nil {
		log.Fatalf("Error in load config: %v", err)
	}

	cfg, err := parsConfig(v)
	if err != nil{
		log.Fatalf("Error in pars config: %v",err)
	}
	return cfg
}

func parsConfig(v *viper.Viper) (*Config, error){
	var cfg Config
	err := v.Unmarshal(&cfg)
	if err != nil{
		log.Printf("Unable to pars config: %v", err)
		return nil, err
	}
	return &cfg, nil
}


func loadConfig(fileType, fileName string) (*viper.Viper, error){
	v := viper.New()
	v.SetConfigFile(fileType)
	v.SetConfigName(fileName)
	v.AddConfigPath(".")
	v.AutomaticEnv()

	err := v.ReadInConfig()
	if err != nil {
		log.Printf("Unable to read config: %v", err)
		if _, ok := err.(viper.ConfigFileNotFoundError); ok{
			return nil, errors.New("config file not found...")
		}
		return nil, err
	}

	return v, nil
}

func getConfigPath(env string) string {
	switch {
	case env == "docker":
		return "config/config-docker"
	case env == "production":
		return "config/config-production"
	default:
		return "config/config-development"
	}
}
