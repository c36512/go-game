CREATE TABLE scan_checkpoint
(
    id         BIGINT PRIMARY KEY AUTO_INCREMENT,
    task_name  VARCHAR(64) NOT NULL COMMENT '任务名，如 user_stat_daily',
    source_table VARCHAR(64) NOT NULL COMMENT '被扫的表',
    last_id    BIGINT      NOT NULL DEFAULT 0 COMMENT '已扫描到的最大ID',
    updated_at TIMESTAMP            DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_task_table (task_name, table_name)
);