package model

import "time"

// CreateTopicRequest 创建主题请求
type CreateTopicRequest struct {
	Name             string `json:"name" binding:"required,max=128"`
	Description      string `json:"description" binding:"max=1024"`
	MaxRetries       int    `json:"max_retries" binding:"min=0,max=100"`
	RetryDelaySeconds int   `json:"retry_delay_seconds" binding:"min=1,max=86400"`
	MaxSizeBytes     int64  `json:"max_size_bytes" binding:"min=1048576"`
}

// UpdateTopicRequest 更新主题请求
type UpdateTopicRequest struct {
	Description      *string `json:"description" binding:"omitempty,max=1024"`
	MaxRetries       *int    `json:"max_retries" binding:"omitempty,min=0,max=100"`
	RetryDelaySeconds *int   `json:"retry_delay_seconds" binding:"omitempty,min=1,max=86400"`
	MaxSizeBytes     *int64  `json:"max_size_bytes" binding:"omitempty,min=1048576"`
	IsActive         *bool   `json:"is_active"`
}

// PublishMessageRequest 发布消息请求
type PublishMessageRequest struct {
	Topic       string    `json:"topic" binding:"required,max=128"`
	Payload     string    `json:"payload" binding:"required"`
	Priority    int       `json:"priority" binding:"min=0,max=10"`
	AvailableAt time.Time `json:"available_at"`
}

// PublishMessageResponse 发布消息响应
type PublishMessageResponse struct {
	MessageID int64 `json:"message_id"`
}

// PullMessageRequest 拉取消息请求
type PullMessageRequest struct {
	Topic    string `json:"topic" binding:"required,max=128"`
	MaxBatch int    `json:"max_batch" binding:"min=1,max=100"`
	Timeout  int    `json:"timeout" binding:"min=1,max=300"`
}

// PullMessageResponse 拉取消息响应
type PullMessageResponse struct {
	Messages []MessageItem `json:"messages"`
}

// MessageItem 消息项
type MessageItem struct {
	ID         int64     `json:"id"`
	TopicID    int64     `json:"topic_id"`
	Payload    string    `json:"payload"`
	Priority   int       `json:"priority"`
	RetryCount int       `json:"retry_count"`
	CreatedAt  time.Time `json:"created_at"`
}

// AckMessageRequest 确认消息请求
type AckMessageRequest struct {
	Topic     string `json:"topic" binding:"required,max=128"`
	MessageID int64  `json:"message_id" binding:"required,min=1"`
	Success   bool   `json:"success"`
	Error     string `json:"error"`
}

// CreateSubscriberRequest 创建订阅者请求
type CreateSubscriberRequest struct {
	Topic string `json:"topic" binding:"required,max=128"`
	Name  string `json:"name" binding:"required,max=128"`
	Token string `json:"token" binding:"required,max=256"`
}

// UpdateSubscriberRequest 更新订阅者请求
type UpdateSubscriberRequest struct {
	Token    *string `json:"token" binding:"omitempty,max=256"`
	IsActive *bool   `json:"is_active"`
}

// DLQProcessRequest 死信消息处理请求
type DLQProcessRequest struct {
	Action      string `json:"action" binding:"required,oneof=retry delete mark_processed"`
	ProcessedBy string `json:"processed_by" binding:"required,max=128"`
}

// Response 通用响应
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// PaginationRequest 分页请求
type PaginationRequest struct {
	Page     int `form:"page" binding:"min=1"`
	PageSize int `form:"page_size" binding:"min=1,max=100"`
}

// PaginationResponse 分页响应
type PaginationResponse struct {
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
	Items    interface{} `json:"items"`
}
