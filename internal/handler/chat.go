package handler

import (
	"OnCallAgent/internal/server/chatServer"

	"github.com/gin-gonic/gin"
)

type ChatRequest struct {
	Question string `json:"question" binding:"required"`
	ID       string `json:"id" binding:"required"`
}

type ChatHandler struct {
	srv chatServer.ChatServer
}

func NewChatHandler(srv chatServer.ChatServer) *ChatHandler {
	return &ChatHandler{srv: srv}
}

func (h *ChatHandler) Chat() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req ChatRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"message": "invalid params"})
			return
		}
		ans, err := h.srv.Chat(c.Request.Context(), req.Question, req.ID)
		if err != nil {
			c.JSON(500, gin.H{"message": err.Error()})
			return
		}
		c.JSON(200, gin.H{"message": ans})
	}
}
