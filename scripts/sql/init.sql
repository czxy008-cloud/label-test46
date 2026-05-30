-- =============================================
-- 分布式短消息队列服务 - 数据库初始化脚本
-- 数据库: PostgreSQL 12+
-- 描述: 创建消息队列所需的所有表结构、索引和约束
-- =============================================

-- =============================================
-- 1. 主题表 (topics)
-- 描述: 存储消息主题信息，每个主题代表一类消息
-- =============================================
CREATE TABLE IF NOT EXISTS topics (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(128) NOT NULL UNIQUE,
    description TEXT,
    max_retries INTEGER NOT NULL DEFAULT 3,
    retry_delay_seconds INTEGER NOT NULL DEFAULT 60,
    max_size_bytes BIGINT NOT NULL DEFAULT 104857600,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 主题名称索引
CREATE UNIQUE INDEX IF NOT EXISTS idx_topics_name ON topics(name);
-- 主题状态索引
CREATE INDEX IF NOT EXISTS idx_topics_active ON topics(is_active);

COMMENT ON TABLE topics IS '消息主题表';
COMMENT ON COLUMN topics.name IS '主题名称，唯一标识';
COMMENT ON COLUMN topics.description IS '主题描述信息';
COMMENT ON COLUMN topics.max_retries IS '消息最大重试次数';
COMMENT ON COLUMN topics.retry_delay_seconds IS '重试间隔时间（秒）';
COMMENT ON COLUMN topics.max_size_bytes IS '主题最大存储容量（字节）';
COMMENT ON COLUMN topics.is_active IS '主题是否启用';

-- =============================================
-- 2. 订阅者表 (subscribers)
-- 描述: 存储订阅者信息，记录哪些服务订阅了哪些主题
-- =============================================
CREATE TABLE IF NOT EXISTS subscribers (
    id BIGSERIAL PRIMARY KEY,
    topic_id BIGINT NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    name VARCHAR(128) NOT NULL,
    token VARCHAR(256) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(topic_id, name)
);

-- 主题ID索引
CREATE INDEX IF NOT EXISTS idx_subscribers_topic_id ON subscribers(topic_id);
-- 订阅者名称索引
CREATE INDEX IF NOT EXISTS idx_subscribers_name ON subscribers(name);
-- 订阅者状态索引
CREATE INDEX IF NOT EXISTS idx_subscribers_active ON subscribers(is_active);

COMMENT ON TABLE subscribers IS '订阅者信息表';
COMMENT ON COLUMN subscribers.topic_id IS '关联的主题ID';
COMMENT ON COLUMN subscribers.name IS '订阅者名称';
COMMENT ON COLUMN subscribers.token IS '订阅者认证Token';
COMMENT ON COLUMN subscribers.is_active IS '订阅者是否启用';

-- =============================================
-- 3. 消息表 (messages)
-- 描述: 存储待消费的消息，支持优先级和状态管理
-- =============================================
CREATE TABLE IF NOT EXISTS messages (
    id BIGSERIAL PRIMARY KEY,
    topic_id BIGINT NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    payload TEXT NOT NULL,
    priority INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(32) NOT NULL DEFAULT 'PENDING',
    retry_count INTEGER NOT NULL DEFAULT 0,
    next_retry_at TIMESTAMP,
    locked_by VARCHAR(128),
    locked_at TIMESTAMP,
    available_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 消息状态枚举类型检查
ALTER TABLE messages ADD CONSTRAINT check_message_status CHECK (
    status IN ('PENDING', 'PROCESSING', 'COMPLETED', 'FAILED')
);

-- 主题+状态+优先级复合索引（用于高效拉取消息）
CREATE INDEX IF NOT EXISTS idx_messages_topic_status_priority ON messages(topic_id, status, priority DESC, available_at);
-- 消息状态索引
CREATE INDEX IF NOT EXISTS idx_messages_status ON messages(status);
-- 下次重试时间索引
CREATE INDEX IF NOT EXISTS idx_messages_next_retry ON messages(next_retry_at) WHERE next_retry_at IS NOT NULL;
-- 锁定状态索引
CREATE INDEX IF NOT EXISTS idx_messages_locked ON messages(locked_by) WHERE locked_by IS NOT NULL;

COMMENT ON TABLE messages IS '消息队列表';
COMMENT ON COLUMN messages.topic_id IS '关联的主题ID';
COMMENT ON COLUMN messages.payload IS '消息内容（JSON或文本）';
COMMENT ON COLUMN messages.priority IS '消息优先级，数值越大优先级越高';
COMMENT ON COLUMN messages.status IS '消息状态: PENDING(待处理), PROCESSING(处理中), COMPLETED(已完成), FAILED(已失败)';
COMMENT ON COLUMN messages.retry_count IS '已重试次数';
COMMENT ON COLUMN messages.next_retry_at IS '下次可重试时间';
COMMENT ON COLUMN messages.locked_by IS '锁定消息的消费者标识';
COMMENT ON COLUMN messages.locked_at IS '消息锁定时间';
COMMENT ON COLUMN messages.available_at IS '消息可消费时间（用于延迟消息）';

-- =============================================
-- 4. 死信队列表 (dead_letter_messages)
-- 描述: 存储超过最大重试次数的消息，便于后续人工处理
-- =============================================
CREATE TABLE IF NOT EXISTS dead_letter_messages (
    id BIGSERIAL PRIMARY KEY,
    original_message_id BIGINT NOT NULL,
    topic_id BIGINT NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    payload TEXT NOT NULL,
    priority INTEGER NOT NULL DEFAULT 0,
    retry_count INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    processed BOOLEAN NOT NULL DEFAULT FALSE,
    processed_at TIMESTAMP,
    processed_by VARCHAR(128),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 主题ID索引
CREATE INDEX IF NOT EXISTS idx_dlq_topic_id ON dead_letter_messages(topic_id);
-- 处理状态索引
CREATE INDEX IF NOT EXISTS idx_dlq_processed ON dead_letter_messages(processed);
-- 创建时间索引
CREATE INDEX IF NOT EXISTS idx_dlq_created_at ON dead_letter_messages(created_at);

COMMENT ON TABLE dead_letter_messages IS '死信队列表';
COMMENT ON COLUMN dead_letter_messages.original_message_id IS '原始消息ID';
COMMENT ON COLUMN dead_letter_messages.topic_id IS '关联的主题ID';
COMMENT ON COLUMN dead_letter_messages.payload IS '消息内容';
COMMENT ON COLUMN dead_letter_messages.priority IS '消息优先级';
COMMENT ON COLUMN dead_letter_messages.retry_count IS '已重试次数';
COMMENT ON COLUMN dead_letter_messages.last_error IS '最后一次错误信息';
COMMENT ON COLUMN dead_letter_messages.processed IS '是否已处理';
COMMENT ON COLUMN dead_letter_messages.processed_at IS '处理时间';
COMMENT ON COLUMN dead_letter_messages.processed_by IS '处理人';

-- =============================================
-- 5. 消息消费记录表 (consumption_records)
-- 描述: 记录消息消费历史，用于审计和问题排查
-- =============================================
CREATE TABLE IF NOT EXISTS consumption_records (
    id BIGSERIAL PRIMARY KEY,
    message_id BIGINT NOT NULL,
    topic_id BIGINT NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    subscriber_id BIGINT NOT NULL REFERENCES subscribers(id) ON DELETE CASCADE,
    status VARCHAR(32) NOT NULL,
    error_message TEXT,
    duration_ms BIGINT,
    consumed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE consumption_records ADD CONSTRAINT check_consumption_status CHECK (
    status IN ('SUCCESS', 'FAILED', 'REQUEUED')
);

-- 消息ID索引
CREATE INDEX IF NOT EXISTS idx_consumption_message_id ON consumption_records(message_id);
-- 订阅者ID索引
CREATE INDEX IF NOT EXISTS idx_consumption_subscriber_id ON consumption_records(subscriber_id);
-- 消费时间索引
CREATE INDEX IF NOT EXISTS idx_consumption_created_at ON consumption_records(consumed_at);

COMMENT ON TABLE consumption_records IS '消息消费记录表';
COMMENT ON COLUMN consumption_records.message_id IS '消息ID';
COMMENT ON COLUMN consumption_records.topic_id IS '主题ID';
COMMENT ON COLUMN consumption_records.subscriber_id IS '订阅者ID';
COMMENT ON COLUMN consumption_records.status IS '消费状态: SUCCESS(成功), FAILED(失败), REQUEUED(重新入队)';
COMMENT ON COLUMN consumption_records.error_message IS '错误信息（如果消费失败）';
COMMENT ON COLUMN consumption_records.duration_ms IS '消费耗时（毫秒）';

-- =============================================
-- 6. 自动更新时间戳触发器
-- =============================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 为topics表添加更新时间触发器
DROP TRIGGER IF EXISTS update_topics_updated_at ON topics;
CREATE TRIGGER update_topics_updated_at
    BEFORE UPDATE ON topics
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- 为subscribers表添加更新时间触发器
DROP TRIGGER IF EXISTS update_subscribers_updated_at ON subscribers;
CREATE TRIGGER update_subscribers_updated_at
    BEFORE UPDATE ON subscribers
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- 为messages表添加更新时间触发器
DROP TRIGGER IF EXISTS update_messages_updated_at ON messages;
CREATE TRIGGER update_messages_updated_at
    BEFORE UPDATE ON messages
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- =============================================
-- 7. 初始化数据
-- =============================================
-- 插入默认主题
INSERT INTO topics (name, description, max_retries, retry_delay_seconds)
VALUES ('default', '默认主题', 3, 60)
ON CONFLICT (name) DO NOTHING;

-- 插入默认订阅者（Token需要在实际环境中修改）
INSERT INTO subscribers (topic_id, name, token)
VALUES (
    (SELECT id FROM topics WHERE name = 'default'),
    'default-consumer',
    'default-token-2024'
)
ON CONFLICT (topic_id, name) DO NOTHING;
