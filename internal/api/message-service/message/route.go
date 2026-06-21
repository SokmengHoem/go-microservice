package message

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	messagepb "github.com/learnyoutube/white-label-chat/pkg/common/protocol/message"
	"github.com/learnyoutube/white-label-chat/pkg/rpcli"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func RegisterRoutes(router gin.IRouter, messageClient *rpcli.MessageClient) {
	router.GET("/message-rpc/ping", func(c *gin.Context) {
		resp, err := messageClient.Ping(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, pingToMap(resp))
	})

	messageGroup := router.Group("/messages")
	messageGroup.POST("", func(c *gin.Context) {
		var req struct {
			ConversationID string `json:"conversationID" binding:"required"`
			SenderID       string `json:"senderID" binding:"required"`
			Content        string `json:"content" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := messageClient.Create(c.Request.Context(), req.ConversationID, req.SenderID, req.Content)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, messageToMap(resp))
	})

	messageGroup.GET("", func(c *gin.Context) {
		resp, err := messageClient.List(c.Request.Context(), c.Query("conversationID"))
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, listToMap(resp))
	})

	messageGroup.GET("/:id", func(c *gin.Context) {
		resp, err := messageClient.Get(c.Request.Context(), c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, messageToMap(resp))
	})

	messageGroup.PUT("/:id", func(c *gin.Context) {
		var req struct {
			Content string `json:"content" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, err := messageClient.Update(c.Request.Context(), c.Param("id"), req.Content)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, messageToMap(resp))
	})

	messageGroup.DELETE("/:id", func(c *gin.Context) {
		resp, err := messageClient.Delete(c.Request.Context(), c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"deleted": resp.GetDeleted()})
	})
}

func pingToMap(resp *messagepb.PingResp) gin.H {
	return gin.H{
		"service":  resp.GetService(),
		"message":  resp.GetMessage(),
		"database": resp.GetDatabase(),
	}
}

func listToMap(resp *messagepb.ListMessagesResp) gin.H {
	items := make([]gin.H, 0, len(resp.GetItems()))
	for _, item := range resp.GetItems() {
		items = append(items, messageToMap(item))
	}
	return gin.H{"items": items}
}

func messageToMap(message *messagepb.Message) gin.H {
	return gin.H{
		"id":             message.GetId(),
		"conversationID": message.GetConversationId(),
		"senderID":       message.GetSenderId(),
		"content":        message.GetContent(),
		"createdAt":      timestampString(message.GetCreatedAt()),
		"updatedAt":      timestampString(message.GetUpdatedAt()),
	}
}

func timestampString(ts *timestamppb.Timestamp) string {
	if ts == nil {
		return ""
	}
	return ts.AsTime().UTC().Format(time.RFC3339Nano)
}
