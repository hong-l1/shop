-- ============================================================
-- shop_interaction 数据库 (互动服务: 点赞/收藏/评论)
-- ============================================================
USE shop_interaction;

CREATE TABLE IF NOT EXISTS interactions (
  id         BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id    BIGINT  NOT NULL COMMENT '用户ID',
  obj_id     BIGINT  NOT NULL COMMENT '对象ID',
  obj_type   TINYINT NOT NULL COMMENT '1商品 2文章',
  action     TINYINT NOT NULL COMMENT '1点赞 2收藏',
  created_at BIGINT  NOT NULL COMMENT '创建时间(unix毫秒)',
  UNIQUE INDEX idx_user_obj_action (user_id, obj_id, obj_type, action)
) ENGINE=InnoDB COMMENT='点赞/收藏表';

CREATE TABLE IF NOT EXISTS comments (
  id          BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id     BIGINT       NOT NULL COMMENT '用户ID',
  user_name   VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '用户名(冗余)',
  user_avatar VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像(冗余)',
  obj_id      BIGINT       NOT NULL COMMENT '对象ID',
  obj_type    TINYINT      NOT NULL COMMENT '1商品 2文章',
  content     TEXT         NOT NULL COMMENT '评论内容',
  parent_id   BIGINT       NOT NULL DEFAULT 0 COMMENT '父评论ID 0=顶级',
  like_count  INT          NOT NULL DEFAULT 0 COMMENT '点赞数',
  reply_count INT          NOT NULL DEFAULT 0 COMMENT '回复数',
  created_at  BIGINT       NOT NULL COMMENT '创建时间(unix毫秒)',
  INDEX idx_obj (obj_id, obj_type),
  INDEX idx_user (user_id)
) ENGINE=InnoDB COMMENT='评论表';
