package go_redismq

import (
	"crypto/tls"

	"github.com/redis/go-redis/v9"
)

var Group = "GID_Default"
var addr = ""
var password = ""
var database = 0
var redisTLSConfig *tls.Config

type RedisMqConfig struct {
	Group    string
	Addr     string
	Password string
	Database int
	// TLSConfig enables TLS. Leave it nil for a plain TCP connection.
	TLSConfig *tls.Config
}

//type IRedisMqConConfig interface {
//	GetRedisStreamConfig() (res *RedisMqConfig)
//}

//var instance IRedisMqConConfig
//
//func SharedConfig() IRedisMqConConfig {
//	if instance == nil {
//		panic("implement not found for interface IRedisMqConConfig, forgot register?")
//	}
//	return instance
//}

func RegisterRedisMqConfig(one *RedisMqConfig) {
	Assert(one != nil, "RegisterRedisMqConfig GetRedisStreamConfig nil")
	Assert(len(one.Addr) > 0, "RegisterRedisMqConfig Addr is blank")
	Assert(len(one.Group) > 0, "RegisterRedisMqConfig Group is blank")
	Group = one.Group
	addr = one.Addr
	password = one.Password
	redisTLSConfig = nil
	if one.TLSConfig != nil {
		redisTLSConfig = one.TLSConfig.Clone()
	}
	if one.Database >= 0 {
		database = one.Database
	}
}

func GetRedisConfig() *redis.Options {
	if len(addr) == 0 {
		panic("Invalid redismq config, addr forgot setup?")
	}
	options := &redis.Options{
		Addr:     addr,
		Password: password,
		DB:       database,
	}
	if redisTLSConfig != nil {
		options.TLSConfig = redisTLSConfig.Clone()
	}
	return options
}
