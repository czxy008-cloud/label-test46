package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/messagequeue/mq-service/internal/app/model"
	"github.com/messagequeue/mq-service/internal/app/service"
	"github.com/messagequeue/mq-service/pkg/auth"
	"github.com/messagequeue/mq-service/pkg/utils"
)

// MessageHandler 消息处理器
type MessageHandler struct {
	messageService *service.MessageService
}

// NewMessageHandler 创建消息处理器实例
func NewMessageHandler() *MessageHandler {
	return &MessageHandler{
		messageService: service.NewMessageService(),
	}
}

// PublishMessage 发布消息
// @Summary 发布消息
// @Description 向指定主题发布消息
// @Tags 消息管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Subscriber Token or Admin Token"
// @Param request body model.PublishMessageRequest true "消息信息"
// @Success 200 {object} model.Response{data=model.PublishMessageResponse}
// @Failure 400 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/messages/publish [post]
func (h *MessageHandler) PublishMessage(c *gin.Context) {
	token, _ := c.Get("token")
	tokenStr, ok := token.(string)
	if !ok {
		tokenStr = auth.ExtractToken(c.GetHeader("Authorization"))
	}

	var req model.PublishMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body: "+err.Error())
		return
	}

	messageID, err := h.messageService.PublishMessage(&req, tokenStr)
	if err != nil {
		if err.Error() == "topic not found" || err.Error() == "topic is not active" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		if err.Error() == "subscriber not authorized for this topic" {
			utils.ForbiddenResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, model.PublishMessageResponse{MessageID: messageID})
}

// PullMessages 拉取消息
// @Summary 拉取消息
// @Description 从指定主题拉取消息（Pull模式）
// @Tags 消息管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Subscriber Token"
// @Param request body model.PullMessageRequest true "拉取参数"
// @Success 200 {object} model.Response{data=model.PullMessageResponse}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Router /api/v1/messages/pull [post]
func (h *MessageHandler) PullMessages(c *gin.Context) {
	token, _ := c.Get("token")
	tokenStr, ok := token.(string)
	if !ok {
		tokenStr = auth.ExtractToken(c.GetHeader("Authorization"))
	}

	var req model.PullMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body: "+err.Error())
		return
	}

	if req.MaxBatch == 0 {
		req.MaxBatch = 10
	}
	if req.Timeout == 0 {
		req.Timeout = 30
	}

	messages, err := h.messageService.PullMessages(req.Topic, tokenStr, req.MaxBatch, req.Timeout)
	if err != nil {
		if err.Error() == "topic not found" || err.Error() == "topic is not active" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		if err.Error() == "invalid subscriber token for this topic" {
			utils.ForbiddenResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, model.PullMessageResponse{Messages: messages})
}

// AckMessage 确认消息
// @Summary 确认消息
// @Description 确认消息消费结果
// @Tags 消息管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Subscriber Token"
// @Param request body model.AckMessageRequest true "确认信息"
// @Success 200 {object} model.Response
// @Failure 400 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/messages/ack [post]
func (h *MessageHandler) AckMessage(c *gin.Context) {
	token, _ := c.Get("token")
	tokenStr, ok := token.(string)
	if !ok {
		tokenStr = auth.ExtractToken(c.GetHeader("Authorization"))
	}

	var req model.AckMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body: "+err.Error())
		return
	}

	if err := h.messageService.AckMessage(req.Topic, tokenStr, &req); err != nil {
		if err.Error() == "topic not found" || err.Error() == "message not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		if err.Error() == "invalid subscriber token for this topic" {
			utils.ForbiddenResponse(c, err.Error())
			return
		}
		if err.Error() == "message is not in PROCESSING state, cannot ack" {
			utils.BadRequestResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "Message acknowledged successfully"})
}

// GetMessage 获取消息详情
// @Summary 获取消息详情
// @Description 获取消息详情
// @Tags 消息管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param id path int true "消息ID"
// @Success 200 {object} model.Response{data=model.Message}
// @Failure 404 {object} model.Response
// @Router /api/v1/messages/{topic}/{id} [get]
func (h *MessageHandler) GetMessage(c *gin.Context) {
	topicName := c.Param("topic")
	idStr := c.Param("id")
	messageID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid message ID")
		return
	}

	message, err := h.messageService.GetMessage(topicName, messageID)
	if err != nil {
		utils.NotFoundResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, message)
}

// ListMessages 获取消息列表
// @Summary 获取消息列表
// @Description 分页获取消息列表
// @Tags 消息管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param status query string false "消息状态过滤"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.Response{data=model.PaginationResponse{items=[]model.Message}}
// @Router /api/v1/messages/{topic} [get]
func (h *MessageHandler) ListMessages(c *gin.Context) {
	topicName := c.Param("topic")
	status := c.Query("status")

	var req model.PaginationRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid query params: "+err.Error())
		return
	}

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	messages, total, err := h.messageService.ListMessages(topicName, status, req.Page, req.PageSize)
	if err != nil {
		if err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.PaginationResponse(c, total, req.Page, req.PageSize, messages)
}

// DeleteMessage 删除消息
// @Summary 删除消息
// @Description 删除指定消息
// @Tags 消息管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param id path int true "消息ID"
// @Success 200 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/messages/{topic}/{id} [delete]
func (h *MessageHandler) DeleteMessage(c *gin.Context) {
	topicName := c.Param("topic")
	idStr := c.Param("id")
	messageID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid message ID")
		return
	}

	if err := h.messageService.DeleteMessage(topicName, messageID); err != nil {
		if err.Error() == "message not found" || err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "Message deleted successfully"})
}

// GetStats 获取主题统计
// @Summary 获取主题消息统计
// @Description 获取主题消息统计信息
// @Tags 消息管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token or Subscriber Token"
// @Param topic path string true "主题名称"
// @Success 200 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/stats/{topic} [get]
func (h *MessageHandler) GetStats(c *gin.Context) {
	topicName := c.Param("topic")
	token, _ := c.Get("token")
	tokenStr, ok := token.(string)
	if !ok {
		tokenStr = auth.ExtractToken(c.GetHeader("Authorization"))
	}

	stats, err := h.messageService.GetStats(topicName, tokenStr)
	if err != nil {
		if err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		if err.Error() == "not authorized to view stats for this topic" {
			utils.ForbiddenResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, stats)
}
