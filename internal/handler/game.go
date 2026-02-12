package handler

import (
	"go-gacha-service/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type GameHandler struct {
	Service *service.PlayerService
}

type GachaRequest struct {
	PlayerId string `json:"player_id" binding:"required"`
}

type LoginRequest struct {
	AccountId int64 `json:"account_id" binding:"required"`
}

func (h *GameHandler) Gacha(c *gin.Context) {
	var req GachaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	card, err := h.Service.Gacha(c.Request.Context(), req.PlayerId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"msg":  "抽卡成功",
		"data": card,
	})
}

func (h *GameHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	pID, err := h.Service.Login(c.Request.Context(), req.AccountId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, gin.H{
		"code":      http.StatusOK,
		"player_id": pID,
		"msg":       "登录成功",
	})
}

func (h *GameHandler) GetProfile(c *gin.Context) {
	pID := c.Query("player_id") // GET 请求从 URL 取参数
	data, err := h.Service.GetPlayerProfile(c.Request.Context(), pID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
	// ... 返回 data ...
	c.JSON(200, gin.H{"code": 200, "data": data})
}
