package initialize

import (
	"fmt"

	"github.com/gunk2/go-base/pkg/settings"
	"github.com/spf13/viper"
)

func LoadConfig() settings.Config {
	v := viper.New()
	v.AddConfigPath("./config/")
	v.SetConfigName("local")
	v.SetConfigType("yaml")
	err := v.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("Failed to read configuration %w \n", err))
	}
	fmt.Println("Server port::", v.GetInt("server.port"))
	var cfg settings.Config
	if err := v.Unmarshal(&cfg); err != nil {
		fmt.Printf("Unable to decode config %v", err)
	}
	return cfg
}
