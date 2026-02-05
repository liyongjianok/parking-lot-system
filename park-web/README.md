
```markdown
# 🖥️ Park-Web 停车场管理系统 (Frontend)

基于 **Vue 3 + Vite + Element Plus** 构建的现代化停车场管理后台前端。
提供了直观的数据大屏、车辆管理、以及独有的**岗亭模拟器**功能。

## 🛠 技术栈

| 组件 | 说明 |
| :--- | :--- |
| **核心框架** | Vue 3 (Composition API) |
| **构建工具** | Vite (秒级热更新) |
| **UI 组件库** | Element Plus |
| **网络请求** | Axios (封装拦截器) |
| **路由管理** | Vue Router 4 |
| **图表库** | ECharts 5 |
| **样式** | CSS / Sass |

## 📂 目录结构

```text
src/
├── api/             # API 接口统一管理 (RESTful 风格)
│   ├── parking.js   # 进出场、支付接口
│   ├── request.js   # Axios 封装 (Token 注入、错误拦截)
│   ├── rule.js      # 规则接口
│   ├── stat.js      # 统计接口
│   └── vehicle.js   # 车辆档案接口
├── assets/          # 静态资源
├── components/      # 公共组件
├── layout/          # 布局组件 (侧边栏、Header)
├── router/          # 路由配置 (含路由守卫)
├── utils/           # 工具函数
│   └── plate.js     # 核心：车牌正则校验与颜色判断工具
├── views/           # 页面视图
│   ├── dashboard/   # 数据概览 (ECharts 图表)
│   ├── login/       # 登录页
│   ├── parking/     # 进出记录与模拟器
│   ├── rule/        # 计费规则配置
│   └── vehicle/     # 车辆档案管理
├── App.vue          # 根组件 (配置了 i18n 中文包)
├── main.js          # 入口文件
└── style.css        # 全局样式 (含车牌颜色定义)

## ✨ 核心功能体验

### 1. 📊 数据仪表盘 (Dashboard)

* 实时展示今日、本月、本年的营收数据。
* ECharts 折线图展示近 7 天的收入趋势。

### 2. 🚙 车辆档案管理

* **智能车牌样式** : 根据 **GB 3648** 标准，自动识别并显示车牌底色（蓝牌、绿牌、黄牌、黑牌）。
* **有效期监控** : 对月租车自动计算有效期，过期显示红色警告。
* **正则校验** : 新增车辆时强制校验车牌格式。

### 3. 🚧 岗亭模拟器 (Simulator)

在“进出记录”页面，无需硬件即可模拟真实场景：

* **模拟入场** : 支持手动录入或选择“无牌车/临时录入”模式。
* **模拟出场** : 自动计算费用，弹出支付确认框。
* **支付闭环** : 点击“支付完成”后，自动调用后端接口抬杆放行。

### 4. ⚙️ 计费规则配置

* 可视化表单配置首段价格、单位价格、封顶金额。
* 支持设置默认规则，即时生效。

## 🚀 开发指南

### 1. 安装依赖

确保本地安装 Node.js (v16+)。

**Bash**

```
npm install
```

### 2. 配置后端地址

本项目默认开启了 Vite 代理以解决跨域问题。
打开 `vite.config.js`，确保代理指向你的 Go 后端端口（默认 8080）：

**JavaScript**

```
proxy: {
  '/api': {
    target: 'http://localhost:8080',
    changeOrigin: true
  }
}
```

### 3. 启动开发服务器

**Bash**

```
npm run dev
```

访问终端显示的地址（通常为 `http://localhost:5173`）。

### 4. 登录系统

默认管理员账号（需后端先初始化）：

* 账号: `admin`
* 密码: `123456`

## 🎨 样式说明 (车牌系统)

在 `utils/plate.js` 和 `style.css` 中实现了车牌逻辑：

* `.plate-blue`: 普通燃油车
* `.plate-green`: 新能源 (渐变色)
* `.plate-yellow`: 大型车/挂车/教练车
* `.plate-black`: 港澳/使领馆
* `.plate-temp`: 临时录入/无牌
