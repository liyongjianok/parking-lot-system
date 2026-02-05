<template>
  <el-config-provider :locale="zhCn">
    <router-view />
  </el-config-provider>
</template>

<script setup>
import { ElConfigProvider } from 'element-plus'
// 引入中文包
import zhCn from 'element-plus/dist/locale/zh-cn.mjs'
</script>

<style>
/* 全局样式重置 */
body {
  margin: 0;
  padding: 0;
  font-family: 'Helvetica Neue', Helvetica, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', '微软雅黑', Arial, sans-serif;
  background-color: #f0f2f5; /* 给整个背景加个浅灰色，看起来更舒服 */
}
/* --- 车牌通用样式 --- */
.plate-badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 4px;
  font-family: "Helvetica Neue", Helvetica, Arial, sans-serif;
  font-weight: bold;
  font-size: 14px;
  border: 1px solid #ddd;
  min-width: 80px;
  text-align: center;
  box-shadow: 0 1px 2px rgba(0,0,0,0.1);
}

/* 🔵 蓝牌 (普通燃油车) */
.plate-blue {
  background-color: #266eff;
  color: white;
  border-color: #266eff;
}

/* 🟢 绿牌 (新能源) - 渐变 */
.plate-green {
  background: linear-gradient(180deg, #f0fbf0 0%, #00bc12 100%); /* 仿新能源渐变 */
  background-color: #00bc12; /* 降级 */
  color: #000;
  border-color: #00bc12;
  box-shadow: 0 1px 2px rgba(0,0,0,0.2);
}

/* 🟡 黄牌 (大车/教练) */
.plate-yellow {
  background-color: #ffc300;
  color: black;
  border-color: #dcb000;
}

/* ⚪ 白牌 (警/军) */
.plate-white {
  background-color: #ffffff;
  color: #333;
  border: 1px solid #999;
}

/* ⚫ 黑牌 (使馆/港澳) */
.plate-black {
  background-color: #333333;
  color: white;
  border-color: #000;
}

/* ⚪ 临时/无牌 (灰色虚线) */
.plate-temp {
  background-color: #f4f4f5;
  color: #909399;
  border: 1px dashed #909399;
}
</style>