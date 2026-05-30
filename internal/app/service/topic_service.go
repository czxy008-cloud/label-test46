package service

import (
	"errors"

	"github.com/messagequeue/mq-service/internal/app/model"
	"github.com/messagequeue/mq-service/internal/pkg/database"
	"gorm.io/gorm"
)

// TopicService 主题服务
type TopicService struct {
	db *gorm.DB
}

// NewTopicService 创建主题服务实例
func NewTopicService() *TopicService {
	return &TopicService{
		db: database.GetDB(),
	}
}

// CreateTopic 创建主题
func (s *TopicService) CreateTopic(req *model.CreateTopicRequest) (*model.Topic, error) {
	var existing model.Topic
	if err := s.db.Where("name = ?", req.Name).First(&existing).Error; err == nil {
		return nil, errors.New("topic already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	topic := &model.Topic{
		Name:              req.Name,
		Description:       req.Description,
		MaxRetries:        req.MaxRetries,
		RetryDelaySeconds: req.RetryDelaySeconds,
		MaxSizeBytes:      req.MaxSizeBytes,
		IsActive:          true,
	}

	if topic.MaxRetries == 0 {
		topic.MaxRetries = 3
	}
	if topic.RetryDelaySeconds == 0 {
		topic.RetryDelaySeconds = 60
	}
	if topic.MaxSizeBytes == 0 {
		topic.MaxSizeBytes = 104857600
	}

	if err := s.db.Create(topic).Error; err != nil {
		return nil, err
	}

	return topic, nil
}

// GetTopic 获取主题详情
func (s *TopicService) GetTopic(name string) (*model.Topic, error) {
	var topic model.Topic
	if err := s.db.Where("name = ?", name).First(&topic).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("topic not found")
		}
		return nil, err
	}
	return &topic, nil
}

// GetTopicByID 根据ID获取主题
func (s *TopicService) GetTopicByID(id int64) (*model.Topic, error) {
	var topic model.Topic
	if err := s.db.Where("id = ?", id).First(&topic).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("topic not found")
		}
		return nil, err
	}
	return &topic, nil
}

// ListTopics 获取主题列表
func (s *TopicService) ListTopics(page, pageSize int) ([]model.Topic, int64, error) {
	var topics []model.Topic
	var total int64

	query := s.db.Model(&model.Topic{})
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("id DESC").Find(&topics).Error; err != nil {
		return nil, 0, err
	}

	return topics, total, nil
}

// UpdateTopic 更新主题
func (s *TopicService) UpdateTopic(name string, req *model.UpdateTopicRequest) (*model.Topic, error) {
	topic, err := s.GetTopic(name)
	if err != nil {
		return nil, err
	}

	if req.Description != nil {
		topic.Description = *req.Description
	}
	if req.MaxRetries != nil {
		topic.MaxRetries = *req.MaxRetries
	}
	if req.RetryDelaySeconds != nil {
		topic.RetryDelaySeconds = *req.RetryDelaySeconds
	}
	if req.MaxSizeBytes != nil {
		topic.MaxSizeBytes = *req.MaxSizeBytes
	}
	if req.IsActive != nil {
		topic.IsActive = *req.IsActive
	}

	if err := s.db.Save(topic).Error; err != nil {
		return nil, err
	}

	return topic, nil
}

// DeleteTopic 删除主题
func (s *TopicService) DeleteTopic(name string) error {
	topic, err := s.GetTopic(name)
	if err != nil {
		return err
	}

	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("topic_id = ?", topic.ID).Delete(&model.ConsumptionRecord{}).Error; err != nil {
			return err
		}
		if err := tx.Where("topic_id = ?", topic.ID).Delete(&model.DeadLetterMessage{}).Error; err != nil {
			return err
		}
		if err := tx.Where("topic_id = ?", topic.ID).Delete(&model.Message{}).Error; err != nil {
			return err
		}
		if err := tx.Where("topic_id = ?", topic.ID).Delete(&model.Subscriber{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(topic).Error; err != nil {
			return err
		}
		return nil
	})
}
