/*
 Navicat Premium Data Transfer

 Source Server         : localhost
 Source Server Type    : MySQL
 Source Server Version : 80033
 Source Host           : localhost:3306
 Source Schema         : soybean

 Target Server Type    : MySQL
 Target Server Version : 80033
 File Encoding         : 65001

 Date: 24/11/2026 11:21:28
*/

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- Table structure for sys_api
-- ----------------------------
DROP TABLE IF EXISTS `sys_api`;
CREATE TABLE `sys_api`  (
  `id` bigint(0) NOT NULL AUTO_INCREMENT,
  `created_at` bigint(0) NULL DEFAULT NULL COMMENT '创建时间',
  `updated_at` bigint(0) NULL DEFAULT NULL COMMENT '更新时间',
  `deleted_at` bigint(0) UNSIGNED NULL DEFAULT 0 COMMENT '是否删除',
  `menu_id` bigint(0) NULL DEFAULT NULL COMMENT '菜单id',
  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '权限名称',
  `desc` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '权限描述',
  `method` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT 'HTTP方法(GET,POST,PUT,DELETE)',
  `path` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '路由路径(比如/api/users)',
  `auth` varchar(1) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '2' COMMENT '是否需要权限1需要2不需要',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `key_method_path`(`method`, `path`) USING BTREE,
  INDEX `idx_sys_api_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 1 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_api
-- ----------------------------

-- ----------------------------
-- Table structure for sys_button
-- ----------------------------
DROP TABLE IF EXISTS `sys_button`;
CREATE TABLE `sys_button`  (
  `id` bigint(0) NOT NULL AUTO_INCREMENT,
  `created_at` bigint(0) NULL DEFAULT NULL COMMENT '创建时间',
  `updated_at` bigint(0) NULL DEFAULT NULL COMMENT '更新时间',
  `deleted_at` bigint(0) UNSIGNED NULL DEFAULT 0 COMMENT '是否删除',
  `menu_id` bigint(0) NULL DEFAULT NULL COMMENT '菜单id',
  `label` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '按钮名',
  `code` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '按钮代码',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_sys_button_code`(`code`) USING BTREE,
  INDEX `idx_sys_button_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_button
-- ----------------------------
INSERT INTO `sys_button` VALUES (1, 1795488051798, 1795488051798, 0, 16, '新增', 'user:add');
INSERT INTO `sys_button` VALUES (2, 1795488051798, 1795488051798, 0, 16, '编辑', 'user:edit');
INSERT INTO `sys_button` VALUES (3, 1795488051798, 1795488051798, 0, 16, '删除', 'user:delete');

-- ----------------------------
-- Table structure for sys_menu
-- ----------------------------
DROP TABLE IF EXISTS `sys_menu`;
CREATE TABLE `sys_menu`  (
  `id` bigint(0) NOT NULL AUTO_INCREMENT,
  `created_at` bigint(0) NULL DEFAULT NULL COMMENT '创建时间',
  `updated_at` bigint(0) NULL DEFAULT NULL COMMENT '更新时间',
  `deleted_at` bigint(0) UNSIGNED NULL DEFAULT 0 COMMENT '是否删除',
  `create_by_user_id` bigint(0) NULL DEFAULT NULL COMMENT '创建人id',
  `update_by_user_id` bigint(0) NULL DEFAULT NULL COMMENT '更新人id',
  `parent_id` bigint(0) NOT NULL COMMENT '父菜单ID,如果为0则为一级菜单',
  `menu_type` varchar(5) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '菜单类型1目录2菜单',
  `menu_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '菜单名称',
  `route_name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '路由名称',
  `route_path` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '路由路径',
  `component` varchar(200) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '组件名称',
  `i18_n_key` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '国际化key',
  `icon_type` varchar(5) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '图标类型1iconify图标你2本地图标',
  `icon` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '图标',
  `status` varchar(1) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL DEFAULT '1' COMMENT '菜单状态1启用2禁用',
  `keep_alive` tinyint(1) NOT NULL COMMENT '是否缓存路由',
  `constant` tinyint(1) NOT NULL COMMENT '是否常量路由',
  `order_by` bigint(0) NOT NULL COMMENT '排序,在同级路由中，越小越靠前',
  `href` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '外链地址',
  `fixed_index_in_tab` bigint(0) NOT NULL COMMENT '固定在标签页中的序号',
  `hide_in_menu` tinyint(1) NOT NULL COMMENT '是否隐藏菜单',
  `active_menu` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '高亮的菜单',
  `multi_tab` tinyint(1) NOT NULL COMMENT '是否支持多页签',
  `query` json NULL COMMENT '路由参数',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_sys_menu_route_name`(`route_name`) USING BTREE,
  INDEX `idx_sys_menu_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 25 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_menu
-- ----------------------------
INSERT INTO `sys_menu` VALUES (1, 1795488051791, 1795488051791, 0, 1, 1, 0, '2', '首页', 'home', '/home', 'layout.base$view.home', 'route.home', '1', 'mdi:monitor-dashboard', '1', 1, 0, 1, '', 0, 0, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (2, 1795488051791, 1795488051791, 0, 1, 1, 0, '1', '系统管理', 'manage', '/manage', 'layout.base', 'route.manage', '1', 'carbon:cloud-service-management', '1', 0, 0, 5, '', 0, 0, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (3, 1795488051791, 1795488051791, 0, 1, 1, 2, '2', '用户管理', 'manage_user', '/manage/user', 'view.manage_user', 'route.manage_user', '1', 'ic:round-manage-accounts', '1', 0, 0, 1, '', 0, 0, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (4, 1795488051791, 1795488051791, 0, 1, 1, 2, '2', '角色管理', 'manage_role', '/manage/role', 'view.manage_role', 'route.manage_role', '1', 'carbon:user-role', '1', 0, 0, 2, '', 0, 0, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (5, 1795488051791, 1795488051791, 0, 1, 1, 2, '2', '菜单管理', 'manage_menu', '/manage/menu', 'view.manage_menu', 'route.manage_menu', '1', 'material-symbols:route', '1', 0, 0, 3, '', 0, 0, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (6, 1795488051791, 1795488051791, 0, 1, 1, 3, '2', '用户详情', 'manage_user-detail', '/manage/user-detail/:id', 'view.manage_user-detail', 'route.manage_user-detail', '', '', '1', 0, 0, 4, '', 0, 1, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (7, 1795488051791, 1795488051791, 0, 1, 1, 0, '2', '关于', 'about', '/about', 'layout.base$view.about', 'route.about', '1', 'fluent:book-information-24-regular', '1', 0, 0, 6, '', 0, 0, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (8, 1795488051791, 1795488051791, 0, 1, 1, 0, '2', '登录', 'login', '/login/:module(pwd-login|code-login|register|reset-pwd|bind-wechat)?', 'layout.blank$view.login', 'route.login', '1', 'mdi:menu', '1', 0, 1, 7, '', 0, 0, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (9, 1795488051791, 1795488051791, 0, 1, 1, 0, '2', '403', '403', '/403', 'layout.blank$view.403', 'route.403', '1', 'mdi:menu', '1', 0, 1, 8, '', 0, 0, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (10, 1795488051791, 1795488051791, 0, 1, 1, 0, '2', '404', '404', '/404', 'layout.blank$view.404', 'route.404', '1', 'mdi:menu', '1', 0, 1, 8, '', 0, 0, '', 0, NULL);
INSERT INTO `sys_menu` VALUES (11, 1795488051791, 1795488051791, 0, 1, 1, 0, '2', '500', '500', '/500', 'layout.blank$view.500', 'route.500', '1', 'mdi:menu', '1', 0, 1, 9, '', 0, 0, '', 0, NULL);

-- ----------------------------
-- Table structure for sys_role
-- ----------------------------
DROP TABLE IF EXISTS `sys_role`;
CREATE TABLE `sys_role`  (
  `id` bigint(0) NOT NULL AUTO_INCREMENT,
  `created_at` bigint(0) NULL DEFAULT NULL COMMENT '创建时间',
  `updated_at` bigint(0) NULL DEFAULT NULL COMMENT '更新时间',
  `deleted_at` bigint(0) UNSIGNED NULL DEFAULT 0 COMMENT '是否删除',
  `create_by_user_id` bigint(0) NULL DEFAULT NULL COMMENT '创建人id',
  `update_by_user_id` bigint(0) NULL DEFAULT NULL COMMENT '更新人id',
  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '角色名称',
  `code` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '角色编码',
  `desc` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '角色描述',
  `status` varchar(1) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '1' COMMENT '是否启用0禁用1启用',
  `home_menu_id` bigint(0) NULL DEFAULT 1 COMMENT '首页菜单id',
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_sys_role_name`(`name`) USING BTREE,
  UNIQUE INDEX `idx_sys_role_code`(`code`) USING BTREE,
  INDEX `idx_sys_role_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_role
-- ----------------------------
INSERT INTO `sys_role` VALUES (1, 1795488051306, 1795488051306, 0, 1, 1, '超级管理员', 'R_SUPER', '系统超级管理员，拥有所有权限', '1', 1);
INSERT INTO `sys_role` VALUES (2, 1795488051789, 1795488051810, 0, 1, 1, '管理员', 'R_ADMIN', '系统超级管理员，拥有所有权限', '1', 1);
INSERT INTO `sys_role` VALUES (3, 1795488051789, 1795488051789, 0, 1, 1, '普通用户', 'R_USER', '普通用户，拥有基本权限', '1', 1);

-- ----------------------------
-- Table structure for sys_role_apis
-- ----------------------------
DROP TABLE IF EXISTS `sys_role_apis`;
CREATE TABLE `sys_role_apis`  (
  `role_model_id` bigint(0) NOT NULL,
  `api_model_id` bigint(0) NOT NULL,
  PRIMARY KEY (`role_model_id`, `api_model_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_role_apis
-- ----------------------------

-- ----------------------------
-- Table structure for sys_role_buttons
-- ----------------------------
DROP TABLE IF EXISTS `sys_role_buttons`;
CREATE TABLE `sys_role_buttons`  (
  `role_model_id` bigint(0) NOT NULL,
  `button_model_id` bigint(0) NOT NULL,
  PRIMARY KEY (`role_model_id`, `button_model_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_role_buttons
-- ----------------------------
INSERT INTO `sys_role_buttons` VALUES (2, 1);
INSERT INTO `sys_role_buttons` VALUES (2, 2);
INSERT INTO `sys_role_buttons` VALUES (2, 3);

-- ----------------------------
-- Table structure for sys_role_menus
-- ----------------------------
DROP TABLE IF EXISTS `sys_role_menus`;
CREATE TABLE `sys_role_menus`  (
  `role_model_id` bigint(0) NOT NULL,
  `menu_model_id` bigint(0) NOT NULL,
  PRIMARY KEY (`role_model_id`, `menu_model_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_role_menus
-- ----------------------------
INSERT INTO `sys_role_menus` VALUES (2, 1);
INSERT INTO `sys_role_menus` VALUES (2, 2);
INSERT INTO `sys_role_menus` VALUES (2, 3);
INSERT INTO `sys_role_menus` VALUES (2, 4);
INSERT INTO `sys_role_menus` VALUES (2, 5);
INSERT INTO `sys_role_menus` VALUES (2, 6);
INSERT INTO `sys_role_menus` VALUES (2, 7);
INSERT INTO `sys_role_menus` VALUES (2, 8);
INSERT INTO `sys_role_menus` VALUES (2, 9);
INSERT INTO `sys_role_menus` VALUES (2, 10);
INSERT INTO `sys_role_menus` VALUES (2, 11);

-- ----------------------------
-- Table structure for sys_user_roles
-- ----------------------------
DROP TABLE IF EXISTS `sys_user_roles`;
CREATE TABLE `sys_user_roles`  (
  `role_model_id` bigint(0) NOT NULL,
  `user_model_id` bigint(0) NOT NULL,
  PRIMARY KEY (`role_model_id`, `user_model_id`) USING BTREE
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_user_roles
-- ----------------------------
INSERT INTO `sys_user_roles` VALUES (1, 1);
INSERT INTO `sys_user_roles` VALUES (2, 2);
INSERT INTO `sys_user_roles` VALUES (3, 3);

-- ----------------------------
-- Table structure for sys_users
-- ----------------------------
DROP TABLE IF EXISTS `sys_users`;
CREATE TABLE `sys_users`  (
  `id` bigint(0) NOT NULL AUTO_INCREMENT,
  `created_at` bigint(0) NULL DEFAULT NULL COMMENT '创建时间',
  `updated_at` bigint(0) NULL DEFAULT NULL COMMENT '更新时间',
  `deleted_at` bigint(0) UNSIGNED NULL DEFAULT 0 COMMENT '是否删除',
  `create_by_id` bigint(0) NULL DEFAULT NULL COMMENT '创建人id',
  `update_by_id` bigint(0) NULL DEFAULT NULL COMMENT '更新人id',
  `user_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `password` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL,
  `status` varchar(1) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '1' COMMENT '是否启用0禁用1启用',
  `user_gender` varchar(1) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT '1' COMMENT '性别1男2女',
  `nick_name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '昵称',
  `user_phone` varchar(11) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '手机号',
  `user_email` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL DEFAULT NULL COMMENT '邮箱',
  `last_login_time` bigint(0) NULL DEFAULT NULL,
  PRIMARY KEY (`id`) USING BTREE,
  UNIQUE INDEX `idx_sys_users_user_name`(`user_name`) USING BTREE,
  INDEX `idx_sys_users_deleted_at`(`deleted_at`) USING BTREE
) ENGINE = InnoDB AUTO_INCREMENT = 4 CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci ROW_FORMAT = Dynamic;

-- ----------------------------
-- Records of sys_users
-- ----------------------------
INSERT INTO `sys_users` VALUES (1, 1795488051306, 1795488051576, 0, 1, 1, 'Soybean', '$2a$10$lKYllCxLEmmO82QWcpe93.OFVWWKH.Hrsqf6qJjs/a7R1i24Xegh2', '1', '1', '超级管理员', '12345678901', 'admin@example.com', 0);
INSERT INTO `sys_users` VALUES (2, 1795488051959, 1795488051961, 0, 1, 1, 'admin', '$2a$10$vxqcQ3N3wMxHKpQ34RmSKuy1B793Kvn9Hr59..HxN8tkdqLeH2DDa', '1', '1', '管理员', '13800138001', 'admin@example.com', 0);
INSERT INTO `sys_users` VALUES (3, 1795488051959, 1795488051963, 0, 1, 1, 'user', '$2a$10$vxqcQ3N3wMxHKpQ34RmSKuy1B793Kvn9Hr59..HxN8tkdqLeH2DDa', '1', '1', '普通用户', '13800138002', 'user@example.com', 0);

SET FOREIGN_KEY_CHECKS = 1;
