package model

import "fmt"

func GetPlayerKey(playerID string) string {
	return fmt.Sprintf("player:profile:%s", playerID)
}
