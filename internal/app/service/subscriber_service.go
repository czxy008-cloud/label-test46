package service

import (
	"errors"

	"github.com/messagequeue/mq-service/internal/app/model"
	"github.com/messagequeue/mq-service/internal/pkg/database"
	"github.com/messagequeue/mq-service/pkg/auth"
	"gorm.io/gorm"
)

// SubscriberService 订阅者服务
type SubscriberService struct {
	db           *gorm.DB
	topicService *TopicService
}

// NewSubscriberService 创建订阅者服务实例
func NewSubscriberService() *SubscriberService {
	return &SubscriberService{
		db:           database.GetDB(),
		topicService: NewTopicService(),
	}
}

// CreateSubscriber 创建订阅者
func (s *SubscriberService) CreateSubscriber(req *model.CreateSubscriberRequest) (*model.Subscriber, error) {
	topic, err := s.topicService.GetTopic(req.Topic)
	if err != nil {
		return nil, err
	}

	var existing model.Subscriber
	if err := s.db.Where("topic_id = ? AND name = ?", topic.ID, req.Name).First(&existing).Error; err == nil {
		return nil, errors.New("subscriber already exists for this topic")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	subscriber := &model.Subscriber{
		TopicID:  topic.ID,
		Name:     req.Name,
		Token:    req.Token,
		IsActive: true,
	}

	if err := s.db.Create(subscriber).Error; err != nil {
		return nil, err
	}

	auth.GetInstance().RefreshSubscriberCache()

	return subscriber, nil
}

// GetSubscriber 获取订阅者详情
func (s *SubscriberService) GetSubscriber(topicName, name string) (*model.Subscriber, error) {
	topic, err := s.topicService.GetTopic(topicName)
	if err != nil {
		return nil, err
	}

	var subscriber model.Subscriber
	if err := s.db.Where("topic_id = ? AND name = ?", topic.ID, name).First(&subscriber).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("subscriber not found")
		}
		return nil, err
	}

	return &subscriber, nil
}

// ListSubscribers 获取订阅者列表
func (s *SubscriberService) ListSubscribers(topicName string, page, pageSize int) ([]model.Subscriber, int64, error) {
	var subscribers []model.Subscriber
	var total int64

	query := s.db.Model(&model.Subscriber{})
	if topicName != "" {
		topic, err := s.topicService.GetTopic(topicName)
		if err != nil {
			return nil, 0, err
		}
		query = query.Where("topic_id = ?", topic.ID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("id DESC").Find(&subscribers).Error; err != nil {
		return nil, 0, err
	}

	return subscribers, total, nil
}

// UpdateSubscriber 更新订阅者
func (s *SubscriberService) UpdateSubscriber(topicName, name string, req *model.UpdateSubscriberRequest) (*model.Subscriber, error) {
	subscriber, err := s.GetSubscriber(topicName, name)
	if err != nil {
		return nil, err
	}

	if req.Token != nil {
		subscriber.Token = *req.Token
	}
	if req.IsActive != nil {
		subscriber.IsActive = *req.IsActive
	}

	if err := s.db.Save(subscriber).Error; err != nil {
		return nil, err
	}

	auth.GetInstance().RefreshSubscriberCache()

	return subscriber, nil
}

// DeleteSubscriber 删除订阅者
func (s *SubscriberService) DeleteSubscriber(topicName, name string) error {
	subscriber, err := s.GetSubscriber(topicName, name)
	if err != nil {
		return err
	}

	if err := s.db.Delete(subscriber).Error; err != nil {
		return err
	}

	auth.GetInstance().RefreshSubscriberCache()

	return nil
}
