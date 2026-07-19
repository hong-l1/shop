-- ============================================================
-- shop_coupon 数据库 (优惠券服务)
-- ============================================================
USE shop_coupon;

CREATE TABLE IF NOT EXISTS coupons (
  id             BIGINT AUTO_INCREMENT PRIMARY KEY,
  name           VARCHAR(100) NOT NULL COMMENT '优惠券名称',
  type           TINYINT      NOT NULL DEFAULT 1 COMMENT '1新人券 2活动券 3满减券 4折扣券',
  amount         BIGINT       NOT NULL COMMENT '优惠金额/折扣(分)',
  min_amount     BIGINT       NOT NULL DEFAULT 0 COMMENT '最低消费(分) 0=无门槛',
  goods_id       BIGINT       NOT NULL DEFAULT 0 COMMENT '限定商品ID 0=通用',
  total          INT          NOT NULL COMMENT '发行总量',
  received       INT          NOT NULL DEFAULT 0 COMMENT '已领取',
  expire_days    BIGINT       NOT NULL COMMENT '有效天数',
  per_user_limit INT          NOT NULL DEFAULT 0 COMMENT '每人限领 0=不限',
  start_time     VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '开始时间',
  end_time       VARCHAR(20)  NOT NULL DEFAULT '' COMMENT '结束时间',
  created_at     BIGINT       NOT NULL COMMENT '创建时间(unix毫秒)',
  updated_at     BIGINT       NOT NULL COMMENT '更新时间(unix毫秒)'
) ENGINE=InnoDB COMMENT='优惠券模板';

CREATE TABLE IF NOT EXISTS user_coupons (
  id          BIGINT AUTO_INCREMENT PRIMARY KEY,
  user_id     BIGINT       NOT NULL COMMENT '用户ID',
  coupon_id   BIGINT       NOT NULL COMMENT '优惠券模板ID',
  coupon_name VARCHAR(100) NOT NULL DEFAULT '' COMMENT '券名称(冗余)',
  amount      BIGINT       NOT NULL COMMENT '优惠金额(分)',
  min_amount  BIGINT       NOT NULL DEFAULT 0 COMMENT '最低消费(分)',
  goods_id    BIGINT       NOT NULL DEFAULT 0 COMMENT '限定商品ID',
  status      TINYINT      NOT NULL DEFAULT 1 COMMENT '1未使用 2已使用 3已过期',
  order_id    BIGINT       NOT NULL DEFAULT 0 COMMENT '使用的订单ID',
  used_at     BIGINT       NULL COMMENT '使用时间(unix毫秒)',
  expire_at   BIGINT       NOT NULL COMMENT '过期时间(unix毫秒)',
  created_at  BIGINT       NOT NULL COMMENT '领取时间(unix毫秒)',
  INDEX idx_user (user_id),
  INDEX idx_coupon (coupon_id),
  INDEX idx_user_status (user_id, status)
) ENGINE=InnoDB COMMENT='用户优惠券';
