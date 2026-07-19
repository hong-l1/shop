-- ============================================================
-- shop_resource 数据库 (文件上传服务)
-- ============================================================
USE shop_resource;

CREATE TABLE IF NOT EXISTS file_info (
  id            BIGINT AUTO_INCREMENT PRIMARY KEY,
  name          VARCHAR(255) NOT NULL COMMENT '文件名',
  url           VARCHAR(500) NOT NULL COMMENT '文件URL',
  uploader_id   BIGINT       NOT NULL DEFAULT 0 COMMENT '上传者ID',
  uploader_type TINYINT      NOT NULL DEFAULT 1 COMMENT '1用户 2管理员',
  file_type     TINYINT      NOT NULL DEFAULT 1 COMMENT '1图片 2视频 3其他',
  created_at    BIGINT       NOT NULL COMMENT '创建时间(unix毫秒)'
) ENGINE=InnoDB COMMENT='文件上传记录';
