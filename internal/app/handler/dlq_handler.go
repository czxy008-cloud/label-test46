package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/messagequeue/mq-service/internal/app/model"
	"github.com/messagequeue/mq-service/internal/app/service"
	"github.com/messagequeue/mq-service/pkg/utils"
)

// DLQHandler 死信队列处理器
type DLQHandler struct {
	dlqService *service.DLQService
}

// NewDLQHandler 创建死信队列处理器实例
func NewDLQHandler() *DLQHandler {
	return &DLQHandler{
		dlqService: service.NewDLQService(),
	}
}

// ListDLQMessages 获取死信消息列表
// @Summary 获取死信消息列表
// @Description 分页获取死信消息列表
// @Tags 死信队列
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param processed query bool false "是否已处理" default(false)
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.Response{data=model.PaginationResponse{items=[]model.DeadLetterMessage}}
// @Router /api/v1/dlq/{topic} [get]
func (h *DLQHandler) ListDLQMessages(c *gin.Context) {
	topicName := c.Param("topic")
	processedStr := c.DefaultQuery("processed", "false")
	processed, _ := strconv.ParseBool(processedStr)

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

	messages, total, err := h.dlqService.ListDLQMessages(topicName, processed, req.Page, req.PageSize)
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

// GetDLQMessage 获取死信消息详情
// @Summary 获取死信消息详情
// @Description 获取死信消息详情
// @Tags 死信队列
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param id path int true "消息ID"
// @Success 200 {object} model.Response{data=model.DeadLetterMessage}
// @Failure 404 {object} model.Response
// @Router /api/v1/dlq/{topic}/{id} [get]
func (h *DLQHandler) GetDLQMessage(c *gin.Context) {
	topicName := c.Param("topic")
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid message ID")
		return
	}

	message, err := h.dlqService.GetDLQMessage(topicName, id)
	if err != nil {
		utils.NotFoundResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, message)
}

// ProcessDLQMessage 处理死信消息
// @Summary 处理死信消息
// @Description 处理死信消息（重试、删除、标记已处理）
// @Tags 死信队列
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param id path int true "消息ID"
// @Param request body model.DLQProcessRequest true "处理操作"
// @Success 200 {object} model.Response
// @Failure 400 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/dlq/{topic}/{id} [post]
func (h *DLQHandler) ProcessDLQMessage(c *gin.Context) {
	topicName := c.Param("topic")
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		utils.BadRequestResponse(c, "Invalid message ID")
		return
	}

	var req model.DLQProcessRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body: "+err.Error())
		return
	}

	if err := h.dlqService.ProcessDLQMessage(topicName, id, &req); err != nil {
		if err.Error() == "dead letter message not found" || err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		if err.Error() == "message already processed" || err.Error() == "invalid action" {
			utils.BadRequestResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "DLQ message processed successfully"})
}

// BatchProcessDLQ 批量处理死信消息
// @Summary 批量处理死信消息
// @Description 批量处理指定主题的所有死信消息
// @Tags 死信队列
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param action query string true "处理操作 (retry|delete|mark_processed)"
// @Param processed_by query string true "处理人"
// @Success 200 {object} model.Response
// @Failure 400 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/dlq/{topic}/batch [post]
func (h *DLQHandler) BatchProcessDLQ(c *gin.Context) {
	topicName := c.Param("topic")
	action := c.Query("action")
	processedBy := c.Query("processed_by")

	if action == "" || processedBy == "" {
		utils.BadRequestResponse(c, "action and processed_by are required")
		return
	}

	count, err := h.dlqService.BatchProcessDLQ(topicName, action, processedBy)
	if err != nil {
		if err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{
		"message":       "Batch process completed",
		"processed_count": count,
	})
}
