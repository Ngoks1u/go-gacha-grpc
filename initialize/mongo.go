package initialize

import (
	"context"
	"fmt"
	"go-gacha-service/global"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func InitMongo() {
	clientOptions := options.Client().ApplyURI(global.ServerConfigObj.Mongo.Uri)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		panic(fmt.Errorf("mongodb connect err: %v", err))
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		panic(fmt.Errorf("mongodb ping err: %v", err))
	}

	global.MongoClient = client
	global.MongoDb = client.Database(global.ServerConfigObj.Mongo.DbName)

	fmt.Println("mongodb connect success")
}
