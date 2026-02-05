
# 🅿️ Park-System 停车场管理系统 (Backend)

基于 **Golang + Gin + GORM + MySQL** 构建的高性能、模块化停车场管理系统后端。
本项目实现了车辆档案管理、进出场模拟、计费规则引擎、数据统计及 JWT 权限认证等核心功能。

## 🛠 技术栈

| 组件              | 技术选型             | 说明                         |
| :---------------- | :------------------- | :--------------------------- |
| **语言**    | Golang 1.18+         | 高并发、高性能               |
| **Web框架** | Gin                  | 轻量级 HTTP Web 框架         |
| **ORM**     | GORM                 | 数据库对象映射，支持自动迁移 |
| **数据库**  | MySQL 8.0+           | 关系型数据存储               |
| **认证**    | JWT (JSON Web Token) | 无状态身份验证中间件         |
| **工具库**  | decimal / time       | 高精度金额计算与时间处理     |

## 📂 目录结构

```text
park-system/
├── config/          # 配置文件 (如需扩展)
├── controller/      # 控制层：处理 HTTP 请求，参数校验
│   ├── parking_controller.go  # 进出场、模拟支付
│   ├── rule_controller.go     # 计费规则管理
│   ├── stat_controller.go     # 仪表盘数据统计
│   ├── user_controller.go     # 用户登录
│   └── vehicle_controller.go  # 车辆档案 CRUD
├── database/        # 数据库初始化连接
│   └── db.go
├── middleware/      # 中间件
│   └── auth_middleware.go     # JWT 认证拦截器
├── model/           # GORM 数据模型 (定义表结构)
│   ├── fee_rule.go            # 计费规则表
│   ├── parking_record.go      # 进出记录表
│   ├── registered_vehicle.go  # 车辆档案表
│   └── sys_user.go            # 系统用户表
├── service/         # 业务逻辑层
│   └── fee_service.go         # 核心计费引擎算法
├── utils/           # 工具类
│   └── jwt.go                 # Token 生成与解析
├── main.go          # 程序入口与路由配置
└── go.mod           # 依赖管理
```


## ✨ 核心功能特性

### 1. 车辆进出场全流程 (Parking Logic)

* **入场** : 自动识别黑白名单、月租车有效期校验。
* **状态管理** : 防止同一车辆重复入场/出场。
* **出场** : 自动计算停车时长，调用计费引擎。
* **支付闭环** : 支持模拟支付接口，支付成功后自动抬杆并更新数据库状态。

### 2. 灵活的计费引擎 (Billing Engine)

支持通过 API 动态配置计费规则，无需重启服务：

* **免费时长** : 如前 15 分钟免费。
* **首段计费** : 如首小时 5 元。
* **分段计费** : 后续每 30 分钟 2 元。
* **每日封顶** : 支持设置 24 小时最高收费金额。

### 3. 数据可视化接口 (Statistics)

* 提供今日、本月、本年收入聚合统计。
* 提供近 7 天收入趋势图数据。

### 4. 安全认证 (Security)

* 基于 JWT 的用户登录。
* 全局路由守卫：除登录接口外，所有业务接口均需携带 Bearer Token。

## 🚀 快速开始

### 1. 环境准备

确保本地已安装 Go 环境和 MySQL 数据库。

### 2. 数据库配置

打开 `database/db.go`，修改 DSN 连接字符串：

**Go**

```
// 格式: 用户名:密码@tcp(IP:端口)/数据库名?charset=utf8mb4...
dsn := "root:your_password@tcp(127.0.0.1:3306)/parking_system?charset=utf8mb4&parseTime=True&loc=Local"
```

*注意：你需要先在 MySQL 中手动创建 `parking_system` 数据库：`CREATE DATABASE parking_system;`*

### 3. 启动项目

**Bash**

```
# 1. 下载依赖
go mod tidy

# 2. 运行项目
go run main.go
```

启动后，系统会自动通过 GORM AutoMigrate 创建所需的 4 张数据表。

### 4. 初始化管理员账号

项目没有注册界面，请直接在数据库执行以下 SQL 创建初始管理员：

**SQL**

```
INSERT INTO `sys_users` (`created_at`, `updated_at`, `deleted_at`, `username`, `password`, `nickname`) 
VALUES (NOW(), NOW(), NULL, 'admin', '123456', '超级管理员');
```

### 5. 初始化默认计费规则

为了防止计费报错，建议插入一条默认规则：

**SQL**

```
INSERT INTO `fee_rules` (`created_at`, `updated_at`, `name`, `is_default`, `free_time`, `base_time`, `base_price`, `unit_time`, `unit_price`, `daily_cap`) 
VALUES (NOW(), NOW(), '标准计费', 1, 15, 60, 5.00, 30, 2.00, 100.00);
```

## 🔌 API 接口概览

 **Base URL** : `http://localhost:8080/api/v1`

| **模块**    | **方法** | **路径**       | **描述**           |
| ----------------- | -------------- | -------------------- | ------------------------ |
| **Auth**    | POST           | `/login`           | 管理员登录，获取 Token   |
| **Stat**    | GET            | `/statistics`      | 获取首页统计数据         |
| **Vehicle** | GET            | `/vehicles`        | 查询车辆档案列表         |
|                   | POST           | `/vehicles`        | 注册新车辆               |
| **Parking** | POST           | `/parking/entry`   | 模拟车辆入场             |
|                   | POST           | `/parking/exit`    | 模拟车辆出场（返回费用） |
|                   | POST           | `/parking/pay`     | 支付订单并离场           |
|                   | GET            | `/parking/records` | 查询进出记录             |
| **Rule**    | POST           | `/rules`           | 配置新的计费规则         |
