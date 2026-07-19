-- ============================================================
-- shop_cart 数据库 (购物车服务)
-- ============================================================
USE shop_cart;

CREATE TABLE IF NOT EXISTS cart (
  id          BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id     BIGINT       NOT NULL COMMENT '用户ID',
  goods_id    BIGINT       NOT NULL COMMENT '商品ID',
  goods_name  VARCHAR(200) NOT NULL DEFAULT '' COMMENT '商品名称(冗余)',
  goods_image VARCHAR(500) NOT NULL DEFAULT '' COMMENT '封面图(冗余)',
  sku_id      BIGINT       NOT NULL DEFAULT 0 COMMENT 'SKU ID',
  count       INT          NOT NULL DEFAULT 1 COMMENT '数量',
  price       BIGINT       NOT NULL COMMENT '加入时单价(分)',
  selected    TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '是否选中',
  created_at  BIGINT       NOT NULL COMMENT '创建时间(unix毫秒)',
  updated_at  BIGINT       NOT NULL COMMENT '更新时间(unix毫秒)',
  INDEX idx_user (user_id),
  UNIQUE INDEX idx_user_goods_sku (user_id, goods_id, sku_id)
) ENGINE=InnoDB COMMENT='购物车';
