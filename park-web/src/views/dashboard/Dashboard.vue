<template>
  <div class="page-container">
    <el-row :gutter="20">
      <el-col :span="8">
        <el-card shadow="hover" class="data-card today">
          <template #header>
            <div class="card-header">
              <span>📅 今日收入</span>
              <el-tag type="success">实时</el-tag>
            </div>
          </template>
          <div class="card-value">￥{{ stats.today_income }}</div>
        </el-card>
      </el-col>
      
      <el-col :span="8">
        <el-card shadow="hover" class="data-card month">
          <template #header>
            <div class="card-header">
              <span>📊 本月累计</span>
            </div>
          </template>
          <div class="card-value">￥{{ stats.month_income }}</div>
        </el-card>
      </el-col>

      <el-col :span="8">
        <el-card shadow="hover" class="data-card year">
          <template #header>
            <div class="card-header">
              <span>💰 本年累计</span>
            </div>
          </template>
          <div class="card-value">￥{{ stats.year_income }}</div>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="chart-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <span>📈 近7天收入趋势</span>
        </div>
      </template>
      <div ref="chartRef" style="width: 100%; height: 400px;"></div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, nextTick } from 'vue'
import * as echarts from 'echarts'
import { getStatistics } from '../../api/stat'

// --- 状态 ---
const stats = reactive({
  today_income: 0,
  month_income: 0,
  year_income: 0
})

const chartRef = ref(null) // 绑定 DOM
let myChart = null

// --- 方法 ---
const initChart = (dateList, valueList) => {
  // 1. 初始化 ECharts 实例
  if (myChart != null) {
    myChart.dispose()
  }
  myChart = echarts.init(chartRef.value)

  // 2. 配置项
  const option = {
    tooltip: {
      trigger: 'axis'
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: dateList //后端返回的日期
    },
    yAxis: {
      type: 'value',
      name: '金额 (元)'
    },
    series: [
      {
        name: '收入',
        type: 'line',
        stack: 'Total',
        data: valueList, // 后端返回的金额
        smooth: true,    // 平滑曲线
        areaStyle: {     // 区域填充颜色
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(64, 158, 255, 0.5)' },
            { offset: 1, color: 'rgba(64, 158, 255, 0.1)' }
          ])
        },
        itemStyle: {
          color: '#409EFF'
        }
      }
    ]
  }

  // 3. 渲染
  myChart.setOption(option)
}

const loadData = async () => {
  const res = await getStatistics()
  const data = res.data

  // 更新数字
  stats.today_income = data.today_income
  stats.month_income = data.month_income
  stats.year_income = data.year_income

  // 更新图表
  // 确保 DOM 已经渲染完再绘图
  nextTick(() => {
    initChart(data.chart_date, data.chart_data)
  })
}

// 窗口大小变化时，图表自适应
window.addEventListener('resize', () => {
  myChart && myChart.resize()
})

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.page-container {
  padding: 20px;
}
.data-card {
  margin-bottom: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: bold;
}
.card-value {
  font-size: 28px;
  font-weight: bold;
  color: #303133;
  text-align: center;
  padding: 10px 0;
}
.chart-card {
  margin-top: 20px;
}

/* 简单的颜色区分 */
.today .card-value { color: #67C23A; }
.month .card-value { color: #409EFF; }
.year .card-value { color: #E6A23C; }
</style>