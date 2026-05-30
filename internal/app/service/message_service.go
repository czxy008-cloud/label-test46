package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/messagequeue/mq-service/internal/app/model"
	"github.com/messagequeue/mq-service/internal/pkg/database"
	"github.com/messagequeue/mq-service/pkg/auth"
	"gorm.io/gorm"
)

// MessageService 消息服务
type MessageService struct {
	db             *gorm.DB
	topicService   *TopicService
	dlqService *DLQService
}

// NewMessageService 创建消息服务实例
func NewMessageService() *MessageService {
	return &MessageService{
		db:           database.GetDB(),
		topicService: NewTopicService(),
		dlqService:   NewDLQService(),
	}
}

// PublishMessage 发布消息
func (s *MessageService) PublishMessage(req *model.PublishMessageRequest, token string) (int64, error) {
	topic, err := s.topicService.GetTopic(req.Topic)
	if err != nil {
		return 0, err
	}

	if !topic.IsActive {
		return 0, errors.New("topic is not active")
	}

	if !auth.GetInstance().ValidateAdminToken(token) {
		_, ok := auth.GetInstance().ValidateSubscriberToken(topic.ID, token)
		if !ok {
			return 0, errors.New("subscriber not authorized for this topic")
		}
	}

	availableAt := req.AvailableAt
	if availableAt.IsZero() {
		availableAt = time.Now()
	}

	message := &model.Message{
		TopicID:     topic.ID,
		Payload:     req.Payload,
		Priority:    req.Priority,
		Status:      model.MessageStatusPending,
		AvailableAt: availableAt,
	}

	if err := s.db.Create(message).Error; err != nil {
		return 0, err
	}

	return message.ID, nil
}

// PullMessages 拉取消息（Pull模式，支持长轮询）
func (s *MessageService) PullMessages(topicName, token string, maxBatch, timeout int) ([]model.MessageItem, error) {
	topic, err := s.topicService.GetTopic(topicName)
	if err != nil {
		return nil, err
	}

	if !topic.IsActive {
		return nil, errors.New("topic is not active")
	}

	subscriber, ok := auth.GetInstance().ValidateSubscriberToken(topic.ID, token)
	if !ok {
		return nil, errors.New("invalid subscriber token for this topic")
	}

	consumerID := fmt.Sprintf("%s-%s", subscriber.Name, uuid.New().String()[:8])

	deadline := time.Now().Add(time.Duration(timeout) * time.Second)
	pollInterval := 200 * time.Millisecond

	for {
		result, err := s.tryPullMessages(topic.ID, consumerID, maxBatch)
		if err != nil {
			return nil, err
		}
		if len(result) > 0 {
			return result, nil
		}

		if time.Now().After(deadline) {
			return []model.MessageItem{}, nil
		}

		time.Sleep(pollInterval)
	}
}

// tryPullMessages 尝试拉取消息（单次）
func (s *MessageService) tryPullMessages(topicID int64, consumerID string, maxBatch int) ([]model.MessageItem, error) {
	now := time.Now()

	var messages []model.Message
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var messageIDs []int64
		err := tx.Raw(`
			SELECT id FROM messages
			WHERE topic_id = ? 
			AND ((status = ? AND available_at <= ?) OR (status = ? AND next_retry_at <= ?))
			ORDER BY priority DESC, created_at ASC
			LIMIT ?
			FOR UPDATE SKIP LOCKED
		`, topicID, model.MessageStatusPending, now, model.MessageStatusFailed, now, maxBatch).Scan(&messageIDs).Error
		if err != nil {
			return err
		}

		if len(messageIDs) == 0 {
			return nil
		}

		err = tx.Model(&model.Message{}).
			Where("id IN ?", messageIDs).
			Updates(map[string]interface{}{
				"status":     model.MessageStatusProcessing,
				"locked_by": consumerID,
				"locked_at": now,
			}).Error
		if err != nil {
			return err
		}

		return tx.Where("locked_by = ? AND topic_id = ?", consumerID, topicID).Find(&messages).Error
	})

	if err != nil {
		return nil, err
	}

	result := make([]model.MessageItem, 0, len(messages))
	for _, msg := range messages {
		result = append(result, model.MessageItem{
			ID:         msg.ID,
			TopicID:    msg.TopicID,
			Payload:    msg.Payload,
			Priority:   msg.Priority,
			RetryCount: msg.RetryCount,
			CreatedAt:  msg.CreatedAt,
		})
	}

	return result, nil
}

// AckMessage 确认消息
func (s *MessageService) AckMessage(topicName, token string, req *model.AckMessageRequest) error {
	topic, err := s.topicService.GetTopic(topicName)
	if err != nil {
		return err
	}

	subscriber, ok := auth.GetInstance().ValidateSubscriberToken(topic.ID, token)
	if !ok {
		return errors.New("invalid subscriber token for this topic")
	}

	startTime := time.Now()

	return s.db.Transaction(func(tx *gorm.DB) error {
		var message model.Message
		if err := tx.Where("id = ? AND topic_id = ?", req.MessageID, topic.ID).First(&message).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("message not found")
			}
			return err
		}

		if message.Status != model.MessageStatusProcessing {
			return errors.New("message is not in PROCESSING state, cannot ack")
		}

		if message.LockedBy == nil || !strings.HasPrefix(*message.LockedBy, subscriber.Name+"-") {
			return errors.New("not authorized to ack this message: message locked by another consumer")
		}

		duration := time.Since(startTime).Milliseconds()

		record := &model.ConsumptionRecord{
			MessageID:    message.ID,
			TopicID:      message.TopicID,
			SubscriberID: subscriber.ID,
			DurationMs:   duration,
			ConsumedAt:   time.Now(),
		}

		if req.Success {
			message.Status = model.MessageStatusCompleted
			record.Status = model.ConsumptionStatusSuccess

			if err := tx.Save(&message).Error; err != nil {
				return err
			}
		} else {
			message.RetryCount++
			record.Status = model.ConsumptionStatusFailed
			record.ErrorMessage = req.Error

			if message.RetryCount >= topic.MaxRetries {
				if err := s.dlqService.moveToDLQ(tx, &message, req.Error); err != nil {
					return err
				}
				if err := tx.Delete(&message).Error; err != nil {
					return err
				}
			} else {
				nextRetry := time.Now().Add(time.Duration(topic.RetryDelaySeconds) * time.Second)
				message.Status = model.MessageStatusFailed
				message.NextRetryAt = &nextRetry
				message.LockedBy = nil
				message.LockedAt = nil

				if err := tx.Save(&message).Error; err != nil {
					return err
				}
			}
		}

		return tx.Create(record).Error
	})
}

// GetMessage 获取消息详情
func (s *MessageService) GetMessage(topicName string, messageID int64) (*model.Message, error) {
	topic, err := s.topicService.GetTopic(topicName)
	if err != nil {
		return nil, err
	}

	var message model.Message
	if err := s.db.Where("id = ? AND topic_id = ?", messageID, topic.ID).First(&message).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("message not found")
		}
		return nil, err
	}

	return &message, nil
}

// ListMessages 获取消息列表
func (s *MessageService) ListMessages(topicName, status string, page, pageSize int) ([]model.Message, int64, error) {
	var messages []model.Message
	var total int64

	topic, err := s.topicService.GetTopic(topicName)
	if err != nil {
		return nil, 0, err
	}

	query := s.db.Model(&model.Message{}).Where("topic_id = ?", topic.ID)
	if status != "" {
		query = query.Where("status = ?", status)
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

// DeleteMessage 删除消息
func (s *MessageService) DeleteMessage(topicName string, messageID int64) error {
	topic, err := s.topicService.GetTopic(topicName)
	if err != nil {
		return err
	}

	result := s.db.Where("id = ? AND topic_id = ?", messageID, topic.ID).Delete(&model.Message{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("message not found")
	}

	return nil
}

// GetStats 获取主题消息统计
func (s *MessageService) GetStats(topicName, token string) (map[string]interface{}, error) {
	topic, err := s.topicService.GetTopic(topicName)
	if err != nil {
		return nil, err
	}

	if !auth.GetInstance().ValidateAdminToken(token) {
		_, ok := auth.GetInstance().ValidateSubscriberToken(topic.ID, token)
		if !ok {
			return nil, errors.New("not authorized to view stats for this topic")
		}
	}

	var pendingCount, processingCount, completedCount, failedCount int64

	s.db.Model(&model.Message{}).Where("topic_id = ? AND status = ?", topic.ID, model.MessageStatusPending).Count(&pendingCount)
	s.db.Model(&model.Message{}).Where("topic_id = ? AND status = ?", topic.ID, model.MessageStatusProcessing).Count(&processingCount)
	s.db.Model(&model.Message{}).Where("topic_id = ? AND status = ?", topic.ID, model.MessageStatusCompleted).Count(&completedCount)
	s.db.Model(&model.Message{}).Where("topic_id = ? AND status = ?", topic.ID, model.MessageStatusFailed).Count(&failedCount)

	var dlqCount int64
	s.db.Model(&model.DeadLetterMessage{}).Where("topic_id = ? AND processed = ?", topic.ID, false).Count(&dlqCount)

	return map[string]interface{}{
		"topic":       topicName,
		"pending":    pendingCount,
		"processing": processingCount,
		"completed":  completedCount,
		"failed":     failedCount,
		"dead_letter": dlqCount,
	}, nil
}

// ReleaseExpiredLocks 释放超时未确认的消息锁
func (s *MessageService) ReleaseExpiredLocks(lockTimeoutSeconds int64) (int64, error) {
	timeoutThreshold := time.Now().Add(-time.Duration(lockTimeoutSeconds) * time.Second)

	result := s.db.Model(&model.Message{}).
		Where("status = ? AND locked_at < ?", model.MessageStatusProcessing, timeoutThreshold).
		Updates(map[string]interface{}{
			"status":      model.MessageStatusPending,
			"locked_by":   nil,
			"locked_at":   nil,
		})

	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}
