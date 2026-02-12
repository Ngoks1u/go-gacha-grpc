package initialize

import (
	"fmt"
	"go-gacha-service/global"

	"github.com/spf13/viper"
)

func InitConfig() {
	v := viper.New()

	v.SetConfigFile("./config/config.yaml")

	if err := v.ReadInConfig(); err != nil {
		panic(fmt.Errorf("fatal error config file: %s", err))
	}

	if err := v.Unmarshal(&global.ServerConfigObj); err != nil {
		panic(fmt.Errorf("fatal error config file: %s", err))
	}

	fmt.Println("配置文件读取成功！")
}
