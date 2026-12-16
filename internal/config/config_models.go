package config

import "fmt"

var EmptyPort = fmt.Errorf("empty port")
var InvalidPort = fmt.Errorf("invalid port")

type AuthConfig struct {
	Port        string
	DatabaseURL string
}
