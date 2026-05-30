package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/messagequeue/mq-service/internal/app/model"
	"github.com/messagequeue/mq-service/internal/app/service"
	"github.com/messagequeue/mq-service/pkg/utils"
)

// TopicHandler 主题处理器
type TopicHandler struct {
	topicService *service.TopicService
}

// NewTopicHandler 创建主题处理器实例
func NewTopicHandler() *TopicHandler {
	return &TopicHandler{
		topicService: service.NewTopicService(),
	}
}

// CreateTopic 创建主题
// @Summary 创建主题
// @Description 创建新的消息主题
// @Tags 主题管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param request body model.CreateTopicRequest true "主题信息"
// @Success 200 {object} model.Response{data=model.Topic}
// @Failure 400 {object} model.Response
// @Failure 401 {object} model.Response
// @Router /api/v1/topics [post]
func (h *TopicHandler) CreateTopic(c *gin.Context) {
	var req model.CreateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body: "+err.Error())
		return
	}

	topic, err := h.topicService.CreateTopic(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusConflict, err.Error())
		return
	}

	utils.SuccessResponse(c, topic)
}

// GetTopic 获取主题详情
// @Summary 获取主题详情
// @Description 根据名称获取主题详情
// @Tags 主题管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param name path string true "主题名称"
// @Success 200 {object} model.Response{data=model.Topic}
// @Failure 404 {object} model.Response
// @Router /api/v1/topics/{name} [get]
func (h *TopicHandler) GetTopic(c *gin.Context) {
	name := c.Param("name")

	topic, err := h.topicService.GetTopic(name)
	if err != nil {
		utils.NotFoundResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, topic)
}

// ListTopics 获取主题列表
// @Summary 获取主题列表
// @Description 分页获取主题列表
// @Tags 主题管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.Response{data=model.PaginationResponse{items=[]model.Topic}}
// @Router /api/v1/topics [get]
func (h *TopicHandler) ListTopics(c *gin.Context) {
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

	topics, total, err := h.topicService.ListTopics(req.Page, req.PageSize)
	if err != nil {
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.PaginationResponse(c, total, req.Page, req.PageSize, topics)
}

// UpdateTopic 更新主题
// @Summary 更新主题
// @Description 更新主题配置
// @Tags 主题管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param name path string true "主题名称"
// @Param request body model.UpdateTopicRequest true "更新信息"
// @Success 200 {object} model.Response{data=model.Topic}
// @Failure 400 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/topics/{name} [put]
func (h *TopicHandler) UpdateTopic(c *gin.Context) {
	name := c.Param("name")

	var req model.UpdateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body: "+err.Error())
		return
	}

	topic, err := h.topicService.UpdateTopic(name, &req)
	if err != nil {
		if err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, topic)
}

// DeleteTopic 删除主题
// @Summary 删除主题
// @Description 删除主题及其相关的所有数据
// @Tags 主题管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param name path string true "主题名称"
// @Success 200 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/topics/{name} [delete]
func (h *TopicHandler) DeleteTopic(c *gin.Context) {
	name := c.Param("name")

	if err := h.topicService.DeleteTopic(name); err != nil {
		if err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "Topic deleted successfully"})
}
