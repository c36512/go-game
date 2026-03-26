CREATE TABLE `agent`
(
    `id`                 int(11) NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `user_id`            int(11) NOT NULL DEFAULT '0' COMMENT '用户ID',
    `role`               int(11) NOT NULL DEFAULT '0' COMMENT '角色，1：普通会员，2：代理，3：俱乐部',
    `level_id`           int(11) NOT NULL DEFAULT '0' COMMENT '代理等级ID',
    `commission_balance` decimal(10, 2) NOT NULL DEFAULT '0.00' COMMENT '佣金余额（可用/可提现）',
    `total_commission`   decimal(10, 2) NOT NULL DEFAULT '0.00' COMMENT '总共获得的佣金总金额',
    `invite_count`       int(11) NOT NULL DEFAULT '0' COMMENT '邀请人数',
    `hand_count`         int(11) NOT NULL DEFAULT '0' COMMENT '手牌数',
    `created_at`         datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`         datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at`         datetime                DEFAULT NULL COMMENT '删除时间（软删除）',
    `rebate_method`      tinyint(2) NOT NULL DEFAULT '0' COMMENT '返佣方式，1：收益总额返佣，2：收益余额返佣',
    `rebate_is_default`  tinyint(2) NOT NULL DEFAULT '1' COMMENT '是否使用默认返佣，0：不使用，1：使用',
    `rebate_config`      json                    DEFAULT NULL COMMENT '返佣配置（JSON）',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE KEY `uk_user_id` (`user_id`) USING BTREE,
    KEY                  `idx_level_id` (`level_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='代理账户表（用户当前等级及累计数据）\r\n可以认为是代理相关的用户扩展表\r\n如果用户不是代理，但是有邀请人的行为，也会被创建数据并且记录邀请人数';

CREATE TABLE `agent_commission_flow`
(
    `id`                bigint(20) NOT NULL AUTO_INCREMENT,
    `source_user_id`    bigint(20) NOT NULL COMMENT '产生收益的用户',
    `target_agent_id`   bigint(20) NOT NULL COMMENT '获得佣金的代理',
    `relative_level`    int(11) NOT NULL COMMENT '代理相对层级',
    `commission_rate`   decimal(5, 2)  NOT NULL COMMENT '分佣比例',
    `commission_amount` decimal(20, 2) NOT NULL COMMENT '实际佣金',
    `origin_amount`     decimal(20, 2) NOT NULL COMMENT '原始收益金额',
    `biz_id`            bigint(20) DEFAULT NULL COMMENT '业务ID',
    `created_at`        datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`) USING BTREE,
    KEY                 `idx_target_agent` (`target_agent_id`) USING BTREE,
    KEY                 `idx_source_user` (`source_user_id`) USING BTREE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='代理佣金流水表';

CREATE TABLE `agent_level_config_global`
(
    `id`                  int(11) NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `type`                int(11) NOT NULL DEFAULT '1' COMMENT '代理类型：1=初级代理，2=高级代理',
    `level`               int(11) NOT NULL DEFAULT '0' COMMENT '等级值',
    `level_name`          varchar(255) NOT NULL DEFAULT '' COMMENT '代理等级名称',
    `upgrade_condition`   json                  DEFAULT NULL COMMENT '升级条件（JSON）',
    `retain_condition`    json                  DEFAULT NULL COMMENT '保级考核条件（JSON）',
    `promotion_condition` json                  DEFAULT NULL COMMENT '晋升考核条件（JSON）',
    `commission_config`   json                  DEFAULT NULL COMMENT '提佣配置（JSON）',
    `rebate_config`       json                  DEFAULT NULL COMMENT '返佣配置（JSON）',
    `created_at`          datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`          datetime     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at`          datetime              DEFAULT NULL COMMENT '删除时间（逻辑删除/软删除）',
    `rebate_method`       tinyint(2) NOT NULL DEFAULT '0' COMMENT '返佣方式，1：收益总额返佣，2：收益余额返佣',
    PRIMARY KEY (`id`) USING BTREE,
    KEY                   `idx_type_level` (`type`,`level`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='代理等级配置表（包含等级属性、升级/保级/晋升条件及佣金返佣配置）';
CREATE TABLE `agent_level_stats`
(
    `id`                int(11) NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `user_id`           int(11) NOT NULL COMMENT '用户ID',
    `level_id`          int(11) NOT NULL DEFAULT '0',
    `invite_count`      int(11) NOT NULL DEFAULT '0' COMMENT '该等级期间累计邀请人数',
    `hand_card_count`   int(11) NOT NULL DEFAULT '0' COMMENT '该等级期间累计手牌数量',
    `commission_amount` decimal(10, 2) NOT NULL DEFAULT '0.00' COMMENT '该等级期间累计佣金',
    `start_time`        datetime       NOT NULL COMMENT '该等级开始时间',
    `end_time`          datetime                DEFAULT NULL COMMENT '该等级结束时间（NULL表示当前生效）',
    `created_at`        datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`        datetime       NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    KEY                 `idx_user_level` (`user_id`) USING BTREE,
    KEY                 `idx_user_current` (`user_id`,`end_time`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='代理等级周期统计表（用户在每个等级阶段的累计数据）';
CREATE TABLE `agent_promotion_change`
(
    `id`                    int(11) NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `user_id`               int(11) NOT NULL COMMENT '用户ID',
    `old_type`              tinyint(4) NOT NULL COMMENT '升级前代理类型',
    `old_level`             int(11) NOT NULL COMMENT '升级前代理等级',
    `new_type`              tinyint(4) NOT NULL DEFAULT '0' COMMENT '升级后代理类型',
    `new_level`             int(11) NOT NULL DEFAULT '0' COMMENT '升级后代理等级',
    `promotion_type`        tinyint(4) NOT NULL DEFAULT '1' COMMENT '晋升类型：1=自动晋升，2=手动申请',
    `promotion_status`      tinyint(4) NOT NULL DEFAULT '1' COMMENT '晋升状态：1=申请中，2=考核中，3=已通过，4=已拒绝，5=考核失败',
    `assessment_start_time` datetime          DEFAULT NULL COMMENT '考核开始时间',
    `reason`                varchar(255)      DEFAULT '' COMMENT '拒绝或失败原因说明',
    `operator_id`           int(11) NOT NULL DEFAULT '0' COMMENT '操作人ID（0=系统自动）',
    `created_at`            datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`            datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`) USING BTREE,
    KEY                     `idx_user_id` (`user_id`) USING BTREE,
    KEY                     `idx_promotion_status` (`promotion_status`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='代理晋升/升级记录表（历史记录+数据快照）';

CREATE TABLE `user_relation`
(
    `id`            int(11) NOT NULL AUTO_INCREMENT COMMENT '主键ID',
    `ancestor_id`   int(11) NOT NULL DEFAULT '0' COMMENT '祖先ID（上级用户ID）',
    `descendant_id` int(11) NOT NULL COMMENT '后代ID（下级用户ID）',
    `depth`         int(11) NOT NULL DEFAULT '0' COMMENT '层级深度（0=自己，1=直系下级，2=二级下级）',
    `created_at`    datetime                DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at`    datetime                DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    `deleted_at`    datetime                DEFAULT NULL COMMENT '删除时间（软删除）',
    `commission`    decimal(10, 2) NOT NULL DEFAULT '0.00' COMMENT '为邀请者贡献的佣金',
    PRIMARY KEY (`id`) USING BTREE,
    UNIQUE KEY `uk_ancestor_descendant` (`ancestor_id`,`descendant_id`) USING BTREE,
    KEY             `idx_descendant` (`descendant_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=15 DEFAULT CHARSET=utf8mb4 ROW_FORMAT=DYNAMIC COMMENT='用户关系表（闭包表，用于快速查询上下级关系和层级）';