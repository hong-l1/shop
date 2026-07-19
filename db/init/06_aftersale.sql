-- ============================================================
-- shop_aftersale 数据库 (售后/退款服务)
-- ============================================================
USE shop_aftersale;

CREATE TABLE IF NOT EXISTS order_refunds (
  id              BIGINT AUTO_INCREMENT PRIMARY KEY,
  order_id        BIGINT       NOT NULL COMMENT '订单ID',
  user_id         BIGINT       NOT NULL COMMENT '用户ID',
  goods_id        BIGINT       NOT NULL DEFAULT 0 COMMENT '0=整单退款',
  reason          VARCHAR(500) NOT NULL DEFAULT '' COMMENT '退款原因',
  amount          BIGINT       NOT NULL COMMENT '退款金额(分)',
  status          TINYINT      NOT NULL DEFAULT 0 COMMENT '0待审批 1已同意 2已拒绝 3已寄回 4已完成',
  reject_reason   VARCHAR(500) NOT NULL DEFAULT '' COMMENT '拒绝原因',
  return_tracking VARCHAR(100) NOT NULL DEFAULT '' COMMENT '退货物流单号',
  return_carrier  VARCHAR(50)  NOT NULL DEFAULT '' COMMENT '退货物流公司',
  created_at      BIGINT       NOT NULL COMMENT '申请时间(unix毫秒)',
  updated_at      BIGINT       NOT NULL COMMENT '更新时间(unix毫秒)',
  approved_at     BIGINT       NULL COMMENT '审批时间',
  returned_at     BIGINT       NULL COMMENT '寄回时间',
  completed_at    BIGINT       NULL COMMENT '完成时间',
  INDEX idx_order (order_id),
  INDEX idx_user (user_id)
) ENGINE=InnoDB COMMENT='售后退款表';
