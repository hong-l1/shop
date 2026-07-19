-- ============================================================
-- shop_user 数据库 (用户服务)
-- ============================================================
USE shop_user;

CREATE TABLE IF NOT EXISTS users (
  id            BIGINT AUTO_INCREMENT PRIMARY KEY,
  name          VARCHAR(50)  NOT NULL COMMENT '用户名',
  password      VARCHAR(255) NOT NULL COMMENT '密码(bcrypt)',
  avatar        VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像URL',
  sex           TINYINT      NOT NULL DEFAULT 0 COMMENT '0女 1男',
  phone         VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '手机号',
  role          VARCHAR(20)  NOT NULL DEFAULT 'user' COMMENT '角色: user/admin',
  secret_answer VARCHAR(255) NOT NULL DEFAULT '' COMMENT '密保答案',
  create_time   BIGINT       NOT NULL COMMENT '创建时间(unix毫秒)',
  update_time   BIGINT       NOT NULL COMMENT '更新时间(unix毫秒)',
  UNIQUE INDEX idx_name (name)
) ENGINE=InnoDB COMMENT='用户表';

-- 事务发件箱 (Kafka事件)
CREATE TABLE IF NOT EXISTS outbox (
  id         BIGINT AUTO_INCREMENT PRIMARY KEY,
  message_id VARCHAR(36)  NOT NULL COMMENT '消息ID(UUID)',
  topic      VARCHAR(100) NOT NULL COMMENT 'Kafka Topic',
  payload    TEXT         NOT NULL COMMENT '消息体(JSON)',
  status     TINYINT      NOT NULL DEFAULT 0 COMMENT '0待发送 1已发送 -1失败',
  retries    INT          NOT NULL DEFAULT 0 COMMENT '重试次数',
  created_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE INDEX idx_message_id (message_id),
  INDEX idx_status (status, id)
) ENGINE=InnoDB COMMENT='事务发件箱';
