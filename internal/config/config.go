package config

import (
	"os"
)

type Config struct {
	db_url string
	current_user_name string
}

func Read (path string) Config {
	
}

func (Config) SetUser