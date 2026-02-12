package initialize

import (
	"fmt"
	"go-gacha-service/global"

	"go.uber.org/zap"
)

func InitLogger() {
	var logger *zap.Logger
	var err error

	if global.ServerConfigObj.Log.Format == "json" {
		logger, err = zap.NewProduction()
	} else {
		logger, err = zap.NewDevelopment()
	}

	if err != nil {
		panic(fmt.Errorf("init logger error: %v", err))
	}

	global.Log = logger
	fmt.Println("init logger success")
}
