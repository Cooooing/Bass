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
    (now(), now(), 'bbs_admin', '管理定时任务、延迟任务和执行记录。', 'root_menu', NULL, '/scheduler', 'lucide:timer', 10, true),
    (now(), now(), 'bbs_admin', '管理后台账号、角色和菜单权限。', 'root_menu', NULL, '/authorization', 'lucide:shield-check', 20, true)
ON CONFLICT (realm, route) DO UPDATE SET
    sort = EXCLUDED.sort,
    updated_at = now();

WITH permission_seed (description, route, parent_route, icon, sort) AS (
    VALUES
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

WITH permission_seed (description, route, parent_route, sort) AS (
    VALUES
        ('为账号设置其管理域内的角色。', 'permission:authorization.accounts.bind_roles', '/authorization/accounts', 10),
        ('创建或修改自定义角色。', 'permission:authorization.roles.save', '/authorization/roles', 10),
        ('删除自定义角色。', 'permission:authorization.roles.delete', '/authorization/roles', 20),
        ('设置角色拥有的菜单和按钮权限。', 'permission:authorization.roles.bind_permissions', '/authorization/roles', 30),
        ('创建或修改菜单及按钮权限。', 'permission:authorization.permissions.save', '/authorization/permissions', 10),
        ('删除自定义菜单或按钮权限。', 'permission:authorization.permissions.delete', '/authorization/permissions', 20),
        ('删除已停用的 API 目录项。', 'permission:authorization.apis.delete', '/authorization/apis', 10),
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
