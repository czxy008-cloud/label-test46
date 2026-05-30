package model

import (
	"time"
)

// 消息状态常量
const (
	MessageStatusPending    = "PENDING"
	MessageStatusProcessing = "PROCESSING"
	MessageStatusCompleted  = "COMPLETED"
	MessageStatusFailed     = "FAILED"
)

// 消费状态常量
const (
	ConsumptionStatusSuccess  = "SUCCESS"
	ConsumptionStatusFailed   = "FAILED"
	ConsumptionStatusRequeued = "REQUEUED"
)

// Topic 消息主题模型
type Topic struct {
	ID               int64     `gorm:"primaryKey;column:id" json:"id"`
	Name             string    `gorm:"column:name;size:128;unique;not null" json:"name"`
	Description      string    `gorm:"column:description" json:"description"`
	MaxRetries       int       `gorm:"column:max_retries;not null;default:3" json:"max_retries"`
	RetryDelaySeconds int      `gorm:"column:retry_delay_seconds;not null;default:60" json:"retry_delay_seconds"`
	MaxSizeBytes     int64     `gorm:"column:max_size_bytes;not null;default:104857600" json:"max_size_bytes"`
	IsActive         bool      `gorm:"column:is_active;not null;default:true" json:"is_active"`
	CreatedAt        time.Time `gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName 指定表名
func (Topic) TableName() string {
	return "topics"
}

// Subscriber 订阅者模型
type Subscriber struct {
	ID        int64     `gorm:"primaryKey;column:id" json:"id"`
	TopicID   int64     `gorm:"column:topic_id;not null;index" json:"topic_id"`
	Name      string    `gorm:"column:name;size:128;not null" json:"name"`
	Token     string    `gorm:"column:token;size:256;not null" json:"-"`
	IsActive  bool      `gorm:"column:is_active;not null;default:true" json:"is_active"`
	CreatedAt time.Time `gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName 指定表名
func (Subscriber) TableName() string {
	return "subscribers"
}

// Message 消息模型
type Message struct {
	ID          int64      `gorm:"primaryKey;column:id" json:"id"`
	TopicID     int64      `gorm:"column:topic_id;not null;index" json:"topic_id"`
	Payload     string     `gorm:"column:payload;not null" json:"payload"`
	Priority    int        `gorm:"column:priority;not null;default:0" json:"priority"`
	Status      string     `gorm:"column:status;size:32;not null;default:'PENDING';index" json:"status"`
	RetryCount  int        `gorm:"column:retry_count;not null;default:0" json:"retry_count"`
	NextRetryAt *time.Time `gorm:"column:next_retry_at" json:"next_retry_at,omitempty"`
	LockedBy    *string    `gorm:"column:locked_by;size:128" json:"locked_by,omitempty"`
	LockedAt    *time.Time `gorm:"column:locked_at" json:"locked_at,omitempty"`
	AvailableAt time.Time  `gorm:"column:available_at;not null;default:CURRENT_TIMESTAMP;index" json:"available_at"`
	CreatedAt   time.Time  `gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName 指定表名
func (Message) TableName() string {
	return "messages"
}

// DeadLetterMessage 死信消息模型
type DeadLetterMessage struct {
	ID                int64      `gorm:"primaryKey;column:id" json:"id"`
	OriginalMessageID int64      `gorm:"column:original_message_id;not null" json:"original_message_id"`
	TopicID           int64      `gorm:"column:topic_id;not null;index" json:"topic_id"`
	Payload           string     `gorm:"column:payload;not null" json:"payload"`
	Priority          int        `gorm:"column:priority;not null;default:0" json:"priority"`
	RetryCount        int        `gorm:"column:retry_count;not null;default:0" json:"retry_count"`
	LastError         string     `gorm:"column:last_error" json:"last_error,omitempty"`
	Processed         bool       `gorm:"column:processed;not null;default:false;index" json:"processed"`
	ProcessedAt       *time.Time `gorm:"column:processed_at" json:"processed_at,omitempty"`
	ProcessedBy       string     `gorm:"column:processed_by;size:128" json:"processed_by,omitempty"`
	CreatedAt         time.Time  `gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP;index" json:"created_at"`
}

// TableName 指定表名
func (DeadLetterMessage) TableName() string {
	return "dead_letter_messages"
}

// ConsumptionRecord 消费记录模型
type ConsumptionRecord struct {
	ID           int64     `gorm:"primaryKey;column:id" json:"id"`
	MessageID    int64     `gorm:"column:message_id;not null;index" json:"message_id"`
	TopicID      int64     `gorm:"column:topic_id;not null;index" json:"topic_id"`
	SubscriberID int64     `gorm:"column:subscriber_id;not null;index" json:"subscriber_id"`
	Status       string    `gorm:"column:status;size:32;not null" json:"status"`
	ErrorMessage string    `gorm:"column:error_message" json:"error_message,omitempty"`
	DurationMs   int64     `gorm:"column:duration_ms" json:"duration_ms,omitempty"`
	ConsumedAt   time.Time `gorm:"column:consumed_at;not null;default:CURRENT_TIMESTAMP;index" json:"consumed_at"`
}

// TableName 指定表名
func (ConsumptionRecord) TableName() string {
	return "consumption_records"
}
