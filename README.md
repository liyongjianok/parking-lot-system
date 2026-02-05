# 🚗 Smart Parking System (智能停车场管理系统)

> 一个基于 **Golang (Gin)** + **Vue 3 (Element Plus)** 的全栈停车场管理解决方案。
> 实现了车辆档案管理、模拟车辆进出、自定义计费规则引擎、实时数据大屏以及 JWT 安全认证。

![License](https://img.shields.io/badge/license-MIT-blue.svg)
![Go](https://img.shields.io/badge/Backend-Golang_1.18+-00ADD8.svg)
![Vue](https://img.shields.io/badge/Frontend-Vue_3-4FC08D.svg)
![MySQL](https://img.shields.io/badge/Database-MySQL_8.0-4479A1.svg)

## 📖 项目简介

本项目采用前后端分离架构（Monorepo），旨在模拟真实的停车场业务流程。系统包含一个强大的**计费规则引擎**，能够灵活配置首段计费、分时段计费及封顶逻辑。前端内置了**岗亭模拟器**，无需硬件即可体验完整的车辆识别、抬杆、缴费流程。

## 🛠 技术栈

| 领域                      | 技术选型                  | 备注                                     |
| :------------------------ | :------------------------ | :--------------------------------------- |
| **后端 (Backend)**  | Golang, Gin, GORM         | 高性能 RESTful API, 自动迁移表结构       |
| **前端 (Frontend)** | Vue 3, Vite, Element Plus | 现代化 UI, Composition API, ECharts 图表 |
| **数据库 (DB)**     | MySQL 8.0+                | 关系型数据存储                           |
| **认证 (Auth)**     | JWT (JSON Web Token)      | 无状态身份验证, 路由守卫                 |
| **工具 (Utils)**    | Axios, Sass, Decimal      | 网络请求拦截, 样式预处理, 高精度计算     |

## 📂 项目结构

本项目采用单仓库多目录 (Monorepo) 结构：

```text
parking-lot-system/
├── park-system/     # 🔙 后端项目 (Golang)
│   ├── controller/  # 控制层
│   ├── model/       # 数据库模型
│   ├── service/     # 核心业务逻辑 (计费引擎)
│   └── main.go      # 启动入口
│
├── park-web/        # 🖥️ 前端项目 (Vue 3)
│   ├── src/
│   │   ├── api/     # API 接口封装
│   │   ├── views/   # 页面视图 (Dashboard, 模拟器等)
│   │   └── utils/   # 工具类 (车牌正则校验)
│   └── vite.config.js
│
└── README.md        # 项目总说明
```
