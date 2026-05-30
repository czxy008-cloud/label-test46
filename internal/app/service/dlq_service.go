package service

import (
	"errors"
	"time"

	"github.com/messagequeue/mq-service/internal/app/model"
	"github.com/messagequeue/mq-service/internal/pkg/database"
	"gorm.io/gorm"
)

// DLQService 死信队列服务
type DLQService struct {
	db *gorm.DB
}

// NewDLQService 创建死信队列服务实例
func NewDLQService() *DLQService {
	return &DLQService{
		db: database.GetDB(),
	}
}

// moveToDLQ 将消息移入死信队列
func (s *DLQService) moveToDLQ(tx *gorm.DB, message *model.Message, lastError string) error {
	dlqMessage := &model.DeadLetterMessage{
		OriginalMessageID: message.ID,
		TopicID:           message.TopicID,
		Payload:           message.Payload,
		Priority:          message.Priority,
		RetryCount:        message.RetryCount,
		LastError:         lastError,
		Processed:         false,
	}

	return tx.Create(dlqMessage).Error
}

// ListDLQMessages 获取死信消息列表
func (s *DLQService) ListDLQMessages(topicName string, processed bool, page, pageSize int) ([]model.DeadLetterMessage, int64, error) {
	var messages []model.DeadLetterMessage
	var total int64

	topicService := NewTopicService()
	topic, err := topicService.GetTopic(topicName)
	if err != nil {
		return nil, 0, err
	}

	query := s.db.Model(&model.DeadLetterMessage{}).Where("topic_id = ?", topic.ID)
	if !processed {
		query = query.Where("processed = ?", false)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("id DESC").Find(&messages).Error; err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

// GetDLQMessage 获取死信消息详情
func (s *DLQService) GetDLQMessage(topicName string, id int64) (*model.DeadLetterMessage, error) {
	topicService := NewTopicService()
	topic, err := topicService.GetTopic(topicName)
	if err != nil {
		return nil, err
	}

	var message model.DeadLetterMessage
	if err := s.db.Where("id = ? AND topic_id = ?", id, topic.ID).First(&message).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("dead letter message not found")
		}
		return nil, err
	}

	return &message, nil
}

// ProcessDLQMessage 处理死信消息
func (s *DLQService) ProcessDLQMessage(topicName string, id int64, req *model.DLQProcessRequest) error {
	dlqMessage, err := s.GetDLQMessage(topicName, id)
	if err != nil {
		return err
	}

	if dlqMessage.Processed {
		return errors.New("message already processed")
	}

	switch req.Action {
	case "retry":
		return s.retryMessage(dlqMessage)
	case "delete":
		return s.db.Delete(dlqMessage).Error
	case "mark_processed":
		now := time.Now()
		dlqMessage.Processed = true
		dlqMessage.ProcessedAt = &now
		dlqMessage.ProcessedBy = req.ProcessedBy
		return s.db.Save(dlqMessage).Error
	default:
		return errors.New("invalid action")
	}
}

// retryMessage 重试死信消息
func (s *DLQService) retryMessage(dlqMessage *model.DeadLetterMessage) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		message := &model.Message{
			TopicID:    dlqMessage.TopicID,
			Payload:    dlqMessage.Payload,
			Priority:   dlqMessage.Priority,
			Status:     model.MessageStatusPending,
			RetryCount: 0,
			AvailableAt: time.Now(),
		}

		if err := tx.Create(message).Error; err != nil {
			return err
		}

		now := time.Now()
		dlqMessage.Processed = true
		dlqMessage.ProcessedAt = &now
		dlqMessage.ProcessedBy = "system-retry"

		return tx.Save(dlqMessage).Error
	})
}

// BatchProcessDLQ 批量处理死信消息
func (s *DLQService) BatchProcessDLQ(topicName string, action, processedBy string) (int64, error) {
	topicService := NewTopicService()
	topic, err := topicService.GetTopic(topicName)
	if err != nil {
		return 0, err
	}

	var messages []model.DeadLetterMessage
	if err := s.db.Where("topic_id = ? AND processed = ?", topic.ID, false).Find(&messages).Error; err != nil {
		return 0, err
	}

	count := int64(0)
	for _, msg := range messages {
		msgCopy := msg
		req := &model.DLQProcessRequest{
			Action:      action,
			ProcessedBy: processedBy,
		}
		if err := s.ProcessDLQMessage(topic.Name, msgCopy.ID, req); err == nil {
			count++
		}
	}

	return count, nil
}
