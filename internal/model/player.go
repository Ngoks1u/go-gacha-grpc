package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Card struct {
	CardID     int                    `bson:"card_id" json:"cardId"`
	Name       string                 `bson:"name" json:"name"`
	Level      int                    `bson:"level" json:"level"`
	Star       int                    `bson:"star" json:"star"`
	GetTime    time.Time              `bson:"get_time" json:"getTime"`
	Attributes map[string]interface{} `bson:"attributes" json:"attributes"`
}

type Player struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserName  string             `bson:"nick_name" json:"user_name"`
	Password  string             `bson:"password" json:"password"`
	Diamonds  int64              `bson:"diamonds" json:"diamonds"`
	Gold      int64              `bson:"gold" json:"gold"`
	Inventory []Card             `bson:"inventory" json:"inventory"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}
