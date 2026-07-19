-- ============================================================
-- shop_order 数据库 (订单服务)
-- ============================================================
USE shop_order;

CREATE TABLE IF NOT EXISTS orders (
  id                BIGINT AUTO_INCREMENT PRIMARY KEY,
  number            VARCHAR(32)  NOT NULL COMMENT '订单编号',
  user_id           BIGINT       NOT NULL COMMENT '用户ID',
  price             BIGINT       NOT NULL COMMENT '订单金额(分)',
  coupon_price      BIGINT       NOT NULL DEFAULT 0 COMMENT '优惠券金额(分)',
  actual_price      BIGINT       NOT NULL COMMENT '实际支付(分)',
  pay_type          TINYINT      NOT NULL DEFAULT 0 COMMENT '1微信 2支付宝 3云闪付',
  pay_number        VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '支付流水号',
  status            TINYINT      NOT NULL DEFAULT 1 COMMENT '1待支付 2已支付 3已发货 4已收货 5已完成 6已取消',
  user_coupon_id    BIGINT       NOT NULL DEFAULT 0 COMMENT '使用的用户优惠券ID',
  tracking_no       VARCHAR(100) NOT NULL DEFAULT '' COMMENT '物流单号',
  carrier           VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '物流公司',
  consignee_name    VARCHAR(50)  NOT NULL COMMENT '收货人',
  consignee_phone   VARCHAR(20)  NOT NULL COMMENT '收货人手机',
  consignee_address VARCHAR(500) NOT NULL COMMENT '收货地址',
  remark            VARCHAR(500) NOT NULL DEFAULT '' COMMENT '备注',
  created_at        BIGINT       NOT NULL COMMENT '创建时间(unix毫秒)',
  updated_at        BIGINT       NOT NULL COMMENT '更新时间(unix毫秒)',
  paid_at           BIGINT       NULL COMMENT '支付时间',
  shipped_at        BIGINT       NULL COMMENT '发货时间',
  received_at       BIGINT       NULL COMMENT '收货时间',
  UNIQUE INDEX idx_number (number),
  INDEX idx_user (user_id),
  INDEX idx_status (status)
) ENGINE=InnoDB COMMENT='订单主表';

CREATE TABLE IF NOT EXISTS order_goods (
  id           BIGINT AUTO_INCREMENT PRIMARY KEY,
  order_id     BIGINT       NOT NULL COMMENT '订单ID',
  goods_id     BIGINT       NOT NULL COMMENT '商品ID',
  goods_name   VARCHAR(200) NOT NULL DEFAULT '' COMMENT '商品名称(冗余)',
  goods_image  VARCHAR(500) NOT NULL DEFAULT '' COMMENT '封面图(冗余)',
  sku_id       BIGINT       NOT NULL DEFAULT 0 COMMENT 'SKU ID',
  count        INT          NOT NULL COMMENT '数量',
  price        BIGINT       NOT NULL COMMENT '单价(分)',
  coupon_price BIGINT       NOT NULL DEFAULT 0 COMMENT '优惠券分摊(分)',
  actual_price BIGINT       NOT NULL COMMENT '实际支付(分)',
  remark       VARCHAR(500) NOT NULL DEFAULT '' COMMENT '备注',
  INDEX idx_order (order_id)
) ENGINE=InnoDB COMMENT='订单商品表';
