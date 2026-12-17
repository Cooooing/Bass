BEGIN;

-- 只初始化 bbs_admin 的菜单和按钮权限节点，不创建角色、账号授权或 API 绑定。
-- 权限树固定为根菜单、菜单和按钮三层。

INSERT INTO user_rbac_permissions (
    created_at,
    updated_at,
    realm,
    description,
    type,
    parent_id,
    route,
    icon,
    sort,
    enabled
)
VALUES
    (now(), now(), 'bbs_admin', '管理通知模板、规则、站内信与邮件公告和投递记录。', 'root_menu', NULL, '/notification', 'lucide:bell', 10, true),
    (now(), now(), 'bbs_admin', '管理定时任务、延迟任务和执行记录。', 'root_menu', NULL, '/scheduler', 'lucide:timer', 20, true),
    (now(), now(), 'bbs_admin', '管理后台账号、角色和菜单权限。', 'root_menu', NULL, '/authorization', 'lucide:shield-check', 30, true)
ON CONFLICT (realm, route) DO UPDATE SET
    sort = EXCLUDED.sort,
    updated_at = now();

WITH permission_seed (description, route, parent_route, icon, sort) AS (
    VALUES
        ('管理各通道通知模板及其历史版本。', '/notification/templates', '/notification', 'lucide:files', 10),
        ('启用或停用通知规则。', '/notification/rules', '/notification', 'lucide:list-checks', 20),
        ('发布和查看站内信与邮件公告。', '/notification/announcements', '/notification', 'lucide:megaphone', 30),
        ('查询站内信投递记录和内容。', '/notification/deliveries', '/notification', 'lucide:send', 40),
        ('查询管理账号并为账号绑定角色。', '/authorization/accounts', '/authorization', 'lucide:users', 10),
        ('维护角色并绑定菜单和按钮权限。', '/authorization/roles', '/authorization', 'lucide:shield-check', 20),
        ('维护后台菜单和按钮权限。', '/authorization/permissions', '/authorization', 'lucide:panel-top', 30),
        ('查看由管理 BFF 同步的 API 目录。', '/authorization/apis', '/authorization', 'lucide:braces', 40),
        ('查看和维护定时任务配置。', '/scheduler/scheduled-tasks', '/scheduler', 'lucide:clock-3', 10),
        ('查看定时任务执行记录。', '/scheduler/scheduled-task-records', '/scheduler', 'lucide:history', 20),
        ('查看和维护延迟任务配置。', '/scheduler/delayed-tasks', '/scheduler', 'lucide:calendar-clock', 30),
        ('查看延迟任务执行记录。', '/scheduler/delayed-task-records', '/scheduler', 'lucide:history', 40)
)
INSERT INTO user_rbac_permissions (
    created_at,
    updated_at,
    realm,
    description,
    type,
    parent_id,
    route,
    icon,
    sort,
    enabled
)
SELECT
    now(),
    now(),
    'bbs_admin',
    seed.description,
    'menu',
    parent.id,
    seed.route,
    seed.icon,
    seed.sort,
    true
FROM permission_seed AS seed
JOIN user_rbac_permissions AS parent
  ON parent.realm = 'bbs_admin'
 AND parent.route = seed.parent_route
ON CONFLICT (realm, route) DO UPDATE
SET description = EXCLUDED.description,
    type = EXCLUDED.type,
    parent_id = EXCLUDED.parent_id,
    icon = EXCLUDED.icon,
    sort = EXCLUDED.sort,
    enabled = EXCLUDED.enabled,
    updated_at = now();

UPDATE user_rbac_permissions
SET enabled = false,
    updated_at = now()
WHERE realm = 'bbs_admin'
  AND route IN (
      '/notification/templates/email',
      '/notification/templates/tencent-sms',
      '/notification/templates/lark-webhook'
  );

WITH permission_seed (description, route, parent_route, sort) AS (
    VALUES
        ('为账号设置其管理域内的角色。', 'permission:authorization.accounts.bind_roles', '/authorization/accounts', 10),
        ('创建或修改自定义角色。', 'permission:authorization.roles.save', '/authorization/roles', 10),
        ('删除自定义角色。', 'permission:authorization.roles.delete', '/authorization/roles', 20),
        ('设置角色拥有的菜单和按钮权限。', 'permission:authorization.roles.bind_permissions', '/authorization/roles', 30),
        ('创建或修改菜单及按钮权限。', 'permission:authorization.permissions.save', '/authorization/permissions', 10),
        ('删除自定义菜单或按钮权限。', 'permission:authorization.permissions.delete', '/authorization/permissions', 20),
        ('删除已停用的 API 目录项。', 'permission:authorization.apis.delete', '/authorization/apis', 10),
        ('编辑通知模板。', 'permission:notification.templates.update', '/notification/templates', 10),
        ('启用或停用通知规则。', 'permission:notification.rules.update', '/notification/rules', 10),
        ('创建站内信或邮件公告。', 'permission:notification.announcements.create', '/notification/announcements', 10),
        ('查看站内信规则页签。', 'permission:notification.rules.station', '/notification/rules', 20),
        ('查看邮件规则页签。', 'permission:notification.rules.email', '/notification/rules', 21),
        ('查看短信规则页签。', 'permission:notification.rules.tencent_sms', '/notification/rules', 22),
        ('查看飞书规则页签。', 'permission:notification.rules.lark_webhook', '/notification/rules', 23),
        ('查看站内信模板页签。', 'permission:notification.templates.station', '/notification/templates', 20),
        ('查看邮件模板页签。', 'permission:notification.templates.email', '/notification/templates', 21),
        ('查看短信模板页签。', 'permission:notification.templates.tencent_sms', '/notification/templates', 22),
        ('查看飞书模板页签。', 'permission:notification.templates.lark_webhook', '/notification/templates', 23),
        ('查看站内信公告页签。', 'permission:notification.announcements.station', '/notification/announcements', 20),
        ('查看邮件公告页签。', 'permission:notification.announcements.email', '/notification/announcements', 21),
        ('查看站内信投递记录页签。', 'permission:notification.deliveries.station', '/notification/deliveries', 20),
        ('查看邮件投递记录页签。', 'permission:notification.deliveries.email', '/notification/deliveries', 21),
        ('查看短信投递记录页签。', 'permission:notification.deliveries.tencent_sms', '/notification/deliveries', 22),
        ('查看飞书投递记录页签。', 'permission:notification.deliveries.lark_webhook', '/notification/deliveries', 23),
        ('编辑定时与延迟任务配置。', 'permission:scheduler.tasks.save', '/scheduler/scheduled-tasks', 10),
        ('手动触发任务。', 'permission:scheduler.tasks.trigger', '/scheduler/scheduled-tasks', 20),
        ('注册一次延迟任务。', 'permission:scheduler.delayed.schedule', '/scheduler/delayed-tasks', 30),
        ('取消任务执行。', 'permission:scheduler.executions.cancel', '/scheduler/scheduled-task-records', 40)
)
INSERT INTO user_rbac_permissions (
    created_at,
    updated_at,
    realm,
    description,
    type,
    parent_id,
    route,
    sort,
    enabled
)
SELECT
    now(),
    now(),
    'bbs_admin',
    seed.description,
    'button',
    parent.id,
    seed.route,
    seed.sort,
    true
FROM permission_seed AS seed
JOIN user_rbac_permissions AS parent
  ON parent.realm = 'bbs_admin'
 AND parent.route = seed.parent_route
ON CONFLICT (realm, route) DO UPDATE
SET description = EXCLUDED.description,
    type = EXCLUDED.type,
    parent_id = EXCLUDED.parent_id,
    sort = EXCLUDED.sort,
    enabled = EXCLUDED.enabled,
    updated_at = now();

COMMIT;
