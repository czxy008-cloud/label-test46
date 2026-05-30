package auth

import (
	"strings"
	"sync"

	"github.com/messagequeue/mq-service/internal/app/model"
	"github.com/messagequeue/mq-service/internal/pkg/database"
	"gorm.io/gorm"
)

// TokenValidator Token验证器
type TokenValidator struct {
	db            *gorm.DB
	adminToken    string
	subscriberMap sync.Map
}

var (
	instance *TokenValidator
	once     sync.Once
)

// Init 初始化认证模块
func Init(adminToken string) {
	once.Do(func() {
		instance = &TokenValidator{
			db:         database.GetDB(),
			adminToken: adminToken,
		}
		instance.loadSubscribers()
	})
}

// GetInstance 获取认证实例
func GetInstance() *TokenValidator {
	if instance == nil {
		panic("auth not initialized. Call Init() first.")
	}
	return instance
}

// ValidateAdminToken 验证管理员Token
func (v *TokenValidator) ValidateAdminToken(token string) bool {
	return token == v.adminToken
}

// ValidateSubscriberToken 验证订阅者Token并返回订阅者信息
func (v *TokenValidator) ValidateSubscriberToken(topicID int64, token string) (*model.Subscriber, bool) {
	value, ok := v.subscriberMap.Load(topicID)
	if !ok {
		return nil, false
	}

	tokens, ok := value.(map[string]*model.Subscriber)
	if !ok {
		return nil, false
	}

	subscriber, ok := tokens[token]
	if !ok {
		return nil, false
	}

	if !subscriber.IsActive {
		return nil, false
	}

	return subscriber, true
}

// ValidateToken 验证Token（同时支持管理员和订阅者）
func (v *TokenValidator) ValidateToken(token string) bool {
	if v.ValidateAdminToken(token) {
		return true
	}

	found := false
	v.subscriberMap.Range(func(key, value interface{}) bool {
		if tokens, ok := value.(map[string]*model.Subscriber); ok {
			if _, exists := tokens[token]; exists {
				found = true
				return false
			}
		}
		return true
	})

	return found
}

// RefreshSubscriberCache 刷新订阅者缓存
func (v *TokenValidator) RefreshSubscriberCache() {
	v.loadSubscribers()
}

func (v *TokenValidator) loadSubscribers() {
	var subscribers []model.Subscriber
	if err := v.db.Where("is_active = ?", true).Find(&subscribers).Error; err != nil {
		return
	}

	newMap := &sync.Map{}
	for _, sub := range subscribers {
		subCopy := sub
		var tokenMap map[string]*model.Subscriber
		if existing, ok := newMap.Load(sub.TopicID); ok {
			tokenMap = existing.(map[string]*model.Subscriber)
		} else {
			tokenMap = make(map[string]*model.Subscriber)
		}
		tokenMap[subCopy.Token] = &subCopy
		newMap.Store(sub.TopicID, tokenMap)
	}

	v.subscriberMap = *newMap
}

// ExtractToken 从Header中提取Token
func ExtractToken(authHeader string) string {
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
		return parts[1]
	}

	return authHeader
}
