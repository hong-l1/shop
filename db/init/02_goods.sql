-- ============================================================
-- shop_goods 数据库 (商品服务)
-- ============================================================
USE shop_goods;

CREATE TABLE IF NOT EXISTS goods (
  id          BIGINT AUTO_INCREMENT PRIMARY KEY,
  name        VARCHAR(200) NOT NULL COMMENT '商品名称',
  price       BIGINT       NOT NULL COMMENT '价格(分)',
  category_id BIGINT       NOT NULL COMMENT '分类ID',
  brand       VARCHAR(100) NOT NULL DEFAULT '' COMMENT '品牌',
  stock       INT          NOT NULL DEFAULT 0 COMMENT '库存',
  sale        INT          NOT NULL DEFAULT 0 COMMENT '销量',
  tags        VARCHAR(500) NOT NULL DEFAULT '' COMMENT '标签(逗号分隔)',
  detail_info TEXT         COMMENT '详情(JSON)',
  cover_image VARCHAR(500) NOT NULL DEFAULT '' COMMENT '封面图URL',
  created_at  BIGINT       NOT NULL COMMENT '创建时间(unix毫秒)',
  updated_at  BIGINT       NOT NULL COMMENT '更新时间(unix毫秒)',
  INDEX idx_category (category_id)
) ENGINE=InnoDB COMMENT='商品表';

CREATE TABLE IF NOT EXISTS goods_images (
  id         BIGINT AUTO_INCREMENT PRIMARY KEY,
  goods_id   BIGINT       NOT NULL COMMENT '商品ID',
  url        VARCHAR(500) NOT NULL COMMENT '图片URL',
  sort       INT          NOT NULL DEFAULT 0 COMMENT '排序',
  created_at BIGINT       NOT NULL COMMENT '创建时间(unix毫秒)',
  INDEX idx_goods (goods_id)
) ENGINE=InnoDB COMMENT='商品图片表';

CREATE TABLE IF NOT EXISTS categories (
  id        BIGINT AUTO_INCREMENT PRIMARY KEY,
  name      VARCHAR(100) NOT NULL COMMENT '分类名称',
  parent_id BIGINT       NOT NULL DEFAULT 0 COMMENT '父级ID 0=一级',
  level     INT          NOT NULL DEFAULT 1 COMMENT '层级 1/2/3',
  icon_url  VARCHAR(500) NOT NULL DEFAULT '' COMMENT '图标URL',
  sort      INT          NOT NULL DEFAULT 0 COMMENT '排序',
  INDEX idx_parent (parent_id)
) ENGINE=InnoDB COMMENT='商品分类表';
