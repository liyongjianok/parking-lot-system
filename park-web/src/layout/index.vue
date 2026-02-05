<template>
  <div class="app-wrapper">
    <div class="sidebar">
      <div class="logo">停车系统</div>
      <el-menu
        router
        :default-active="$route.path"
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409EFF"
        class="el-menu-vertical"
      >
        <el-menu-item index="/dashboard">
          <el-icon><DataLine /></el-icon>
          <span>数据概览</span>
        </el-menu-item>
        <el-menu-item index="/vehicle">
          <el-icon><Van /></el-icon>
          <span>车辆管理</span>
        </el-menu-item>
        <el-menu-item index="/parking">
          <el-icon><Timer /></el-icon>
          <span>进出记录</span>
        </el-menu-item>
        <el-menu-item index="/rule">
          <el-icon><Money /></el-icon>
          <span>计费规则</span>
        </el-menu-item>
      </el-menu>
    </div>

    <div class="main-container">
      <div class="header">欢迎使用停车场管理系统</div>
      <div class="content">
        <router-view />
      </div>
    </div>
  </div>
</template>

<style scoped>
.app-wrapper {
  display: flex;
  height: 100vh;
  width: 100vw;
}
.sidebar {
  width: 200px;
  background-color: #304156;
  height: 100%;
  display: flex;
  flex-direction: column;
}
.logo {
  height: 50px;
  line-height: 50px;
  text-align: center;
  color: white;
  font-weight: bold;
  font-size: 18px;
  border-bottom: 1px solid #1f2d3d;
}
.el-menu-vertical {
  border-right: none;
}
.main-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.header {
  height: 50px;
  line-height: 50px;
  background: white;
  padding: 0 20px;
  border-bottom: 1px solid #ddd;
  font-size: 14px;
}
.content {
  flex: 1;
  overflow: auto;
  background-color: #f0f2f5;
}
</style>