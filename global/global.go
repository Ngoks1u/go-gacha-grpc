package global

import (
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Name string `mapstructure:"name"`
}

type MongoConfig struct {
	Uri    string `mapstructure:"uri"`
	DbName string `mapstructure:"db_name"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

type GameConfig struct {
	InitialDiamonds int `mapstructure:"initial_diamonds"`
	GachaCost       int `mapstructure:"gacha_cost"`
	StaminaMax      int `mapstructure:"stamina_max"`
}

type Config struct {
	Server ServerConfig `mapstructure:"server"`
	Mongo  MongoConfig  `mapstructure:"mongo"`
	Redis  RedisConfig  `mapstructure:"redis"`
	Log    LogConfig    `mapstructure:"log"`
	Game   GameConfig   `mapstructure:"game"`
}

var (
	ServerConfigObj *Config
	Log             *zap.Logger
	MongoClient     *mongo.Client
	MongoDb         *mongo.Database
	Redis           *redis.Client
)
