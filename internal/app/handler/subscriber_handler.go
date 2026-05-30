package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/messagequeue/mq-service/internal/app/model"
	"github.com/messagequeue/mq-service/internal/app/service"
	"github.com/messagequeue/mq-service/pkg/utils"
)

// SubscriberHandler 订阅者处理器
type SubscriberHandler struct {
	subscriberService *service.SubscriberService
}

// NewSubscriberHandler 创建订阅者处理器实例
func NewSubscriberHandler() *SubscriberHandler {
	return &SubscriberHandler{
		subscriberService: service.NewSubscriberService(),
	}
}

// CreateSubscriber 创建订阅者
// @Summary 创建订阅者
// @Description 创建新的订阅者
// @Tags 订阅者管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param request body model.CreateSubscriberRequest true "订阅者信息"
// @Success 200 {object} model.Response{data=model.Subscriber}
// @Failure 400 {object} model.Response
// @Failure 409 {object} model.Response
// @Router /api/v1/subscribers [post]
func (h *SubscriberHandler) CreateSubscriber(c *gin.Context) {
	var req model.CreateSubscriberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body: "+err.Error())
		return
	}

	subscriber, err := h.subscriberService.CreateSubscriber(&req)
	if err != nil {
		if err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.ErrorResponse(c, http.StatusConflict, err.Error())
		return
	}

	utils.SuccessResponse(c, subscriber)
}

// GetSubscriber 获取订阅者详情
// @Summary 获取订阅者详情
// @Description 获取订阅者详情
// @Tags 订阅者管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param name path string true "订阅者名称"
// @Success 200 {object} model.Response{data=model.Subscriber}
// @Failure 404 {object} model.Response
// @Router /api/v1/subscribers/{topic}/{name} [get]
func (h *SubscriberHandler) GetSubscriber(c *gin.Context) {
	topicName := c.Param("topic")
	name := c.Param("name")

	subscriber, err := h.subscriberService.GetSubscriber(topicName, name)
	if err != nil {
		utils.NotFoundResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, subscriber)
}

// ListSubscribers 获取订阅者列表
// @Summary 获取订阅者列表
// @Description 分页获取订阅者列表
// @Tags 订阅者管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic query string false "主题名称过滤"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Success 200 {object} model.Response{data=model.PaginationResponse{items=[]model.Subscriber}}
// @Router /api/v1/subscribers [get]
func (h *SubscriberHandler) ListSubscribers(c *gin.Context) {
	var req model.PaginationRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid query params: "+err.Error())
		return
	}

	topicName := c.Query("topic")

	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 10
	}

	subscribers, total, err := h.subscriberService.ListSubscribers(topicName, req.Page, req.PageSize)
	if err != nil {
		if err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.PaginationResponse(c, total, req.Page, req.PageSize, subscribers)
}

// UpdateSubscriber 更新订阅者
// @Summary 更新订阅者
// @Description 更新订阅者配置
// @Tags 订阅者管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param name path string true "订阅者名称"
// @Param request body model.UpdateSubscriberRequest true "更新信息"
// @Success 200 {object} model.Response{data=model.Subscriber}
// @Failure 400 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/subscribers/{topic}/{name} [put]
func (h *SubscriberHandler) UpdateSubscriber(c *gin.Context) {
	topicName := c.Param("topic")
	name := c.Param("name")

	var req model.UpdateSubscriberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.BadRequestResponse(c, "Invalid request body: "+err.Error())
		return
	}

	subscriber, err := h.subscriberService.UpdateSubscriber(topicName, name, &req)
	if err != nil {
		if err.Error() == "subscriber not found" || err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, subscriber)
}

// DeleteSubscriber 删除订阅者
// @Summary 删除订阅者
// @Description 删除订阅者
// @Tags 订阅者管理
// @Accept json
// @Produce json
// @Param Authorization header string true "Admin Token"
// @Param topic path string true "主题名称"
// @Param name path string true "订阅者名称"
// @Success 200 {object} model.Response
// @Failure 404 {object} model.Response
// @Router /api/v1/subscribers/{topic}/{name} [delete]
func (h *SubscriberHandler) DeleteSubscriber(c *gin.Context) {
	topicName := c.Param("topic")
	name := c.Param("name")

	if err := h.subscriberService.DeleteSubscriber(topicName, name); err != nil {
		if err.Error() == "subscriber not found" || err.Error() == "topic not found" {
			utils.NotFoundResponse(c, err.Error())
			return
		}
		utils.InternalErrorResponse(c, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "Subscriber deleted successfully"})
}
