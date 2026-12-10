BEGIN;

-- 只初始化 bbs_admin 的菜单和按钮权限节点，不创建角色、账号授权或 API 绑定。
-- 只补入缺失节点；已存在节点不更新。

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
VALUES (
    now(),
    now(),
    'bbs_admin',
    '管理后台账号、角色和菜单权限。',
    'root_menu',
    NULL,
    '/authorization',
    'lucide:shield-check',
    10,
    true
)
ON CONFLICT (realm, route) DO NOTHING;

WITH permission_seed (description, route, icon, sort) AS (
    VALUES
        ('查询管理账号并为账号绑定角色。', '/authorization/accounts', 'lucide:users', 10),
        ('维护角色并绑定菜单和按钮权限。', '/authorization/roles', 'lucide:shield-check', 20),
        ('维护后台菜单和按钮权限。', '/authorization/permissions', 'lucide:panel-top', 30),
        ('查看由管理 BFF 同步的 API 目录。', '/authorization/apis', 'lucide:braces', 40)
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
 AND parent.route = '/authorization'
ON CONFLICT (realm, route) DO NOTHING;

WITH permission_seed (description, route, parent_route, sort) AS (
    VALUES
        ('为账号设置其管理域内的角色。', 'permission:authorization.accounts.bind_roles', '/authorization/accounts', 10),
        ('创建或修改自定义角色。', 'permission:authorization.roles.save', '/authorization/roles', 10),
        ('删除自定义角色。', 'permission:authorization.roles.delete', '/authorization/roles', 20),
        ('设置角色拥有的菜单和按钮权限。', 'permission:authorization.roles.bind_permissions', '/authorization/roles', 30),
        ('创建或修改菜单及按钮权限。', 'permission:authorization.permissions.save', '/authorization/permissions', 10),
        ('删除自定义菜单或按钮权限。', 'permission:authorization.permissions.delete', '/authorization/permissions', 20),
        ('删除已停用的 API 目录项。', 'permission:authorization.apis.delete', '/authorization/apis', 10)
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
ON CONFLICT (realm, route) DO NOTHING;

COMMIT;
