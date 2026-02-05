<template>
  <div class="page-container">
    <el-card class="search-box">
      <el-form :inline="true" :model="queryParams">
        <el-form-item label="车牌号">
          <el-input v-model="queryParams.plate_number" placeholder="搜车牌" clearable @keyup.enter="loadData" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryParams.status" placeholder="全部" clearable style="width: 120px">
            <el-option label="在场" value="0" />
            <el-option label="已出场" value="1" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="loadData">查询</el-button>
        </el-form-item>
      </el-form>
      
      <div class="simulator-box">
        <span class="sim-label">🔴 岗亭模拟器：</span>
        <el-button type="success" size="large" @click="openEntryDialog">模拟车辆入场 🚧</el-button>
        <el-button type="warning" size="large" @click="openExitDialog">模拟车辆出场 🏁</el-button>
      </div>
    </el-card>

    <el-card class="table-box">
      <el-table :data="tableData" border stripe style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" align="center" />
        
        <el-table-column prop="plate_number" label="车牌号" width="140" align="center">
          <template #default="scope">
            <div :class="['plate-badge', `plate-${getPlateColor(scope.row.plate_number)}`]">
              {{ scope.row.plate_number }}
            </div>
          </template>
        </el-table-column>
        
        <el-table-column label="入场信息" min-width="200">
          <template #default="scope">
            <div>时间：{{ formatTime(scope.row.entry_time) }}</div>
            <div style="font-size: 12px; color: #666">通道：{{ scope.row.entry_gate }}</div>
          </template>
        </el-table-column>

        <el-table-column label="出场信息" min-width="200">
          <template #default="scope">
            <div v-if="scope.row.status === 1">
              <div>时间：{{ formatTime(scope.row.exit_time) }}</div>
              <div style="font-size: 12px; color: #666">通道：{{ scope.row.exit_gate }}</div>
            </div>
            <div v-else>
              <el-tag type="success">停放中</el-tag>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="停车费用" width="120" align="center">
          <template #default="scope">
            <span v-if="scope.row.status === 1" style="font-weight: bold; color: #f56c6c">
              ￥{{ scope.row.total_amount }}
            </span>
            <span v-else>-</span>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-box">
        <el-pagination
          v-model:current-page="queryParams.page"
          v-model:page-size="queryParams.page_size"
          :total="total"
          :page-sizes="[10, 20]"
          layout="total, sizes, prev, pager, next"
          @change="loadData"
        />
      </div>
    </el-card>

    <el-dialog title="🚧 模拟车辆入场" v-model="entryVisible" width="450px">
      <el-form ref="entryFormRef" :model="actionForm" :rules="entryRules" label-width="100px">
        
        <el-form-item label="特殊车辆">
          <el-checkbox v-model="isUnlicensed">无牌车 / 临时手动录入</el-checkbox>
        </el-form-item>

        <el-form-item label="车牌号" prop="plate_number">
          <el-input 
            v-model="actionForm.plate_number" 
            :placeholder="isUnlicensed ? '请输入临时标识(如: TEMP001)' : '请输入标准车牌'" 
          >
             <template #prefix v-if="isUnlicensed">
                <el-tag type="info" size="small" style="margin-right:5px">临时</el-tag>
             </template>
          </el-input>
        </el-form-item>

        <el-form-item label="通道">
          <el-select v-model="actionForm.gate_id">
            <el-option label="北门入口 (N1)" value="Gate-N1" />
            <el-option label="南门入口 (S1)" value="Gate-S1" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="entryVisible = false">取消</el-button>
        <el-button type="primary" @click="handleEntrySubmit">确认抬杆</el-button>
      </template>
    </el-dialog>

    <el-dialog title="🏁 模拟车辆出场" v-model="exitVisible" width="400px">
      <el-form :model="actionForm" label-width="80px">
        <el-form-item label="车牌号">
          <el-input v-model="actionForm.plate_number" placeholder="请输入车牌" />
        </el-form-item>
        <el-form-item label="通道">
          <el-select v-model="actionForm.gate_id">
            <el-option label="北门出口 (N2)" value="Gate-N2" />
            <el-option label="南门出口 (S2)" value="Gate-S2" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="exitVisible = false">取消</el-button>
        <el-button type="primary" @click="handleExitSubmit">结算出场</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { getParkingList, vehicleEntry, vehicleExit, payExit } from '../../api/parking'
import { ElMessage, ElNotification, ElMessageBox } from 'element-plus'
import { validatePlate, getPlateColor } from '../../utils/plate' // 引入工具类

// --- 状态 ---
const loading = ref(false)
const tableData = ref([])
const total = ref(0)
const entryVisible = ref(false)
const exitVisible = ref(false)
const entryFormRef = ref(null)

// 是否无牌车/临时录入
const isUnlicensed = ref(false)

const queryParams = reactive({
  page: 1,
  page_size: 10,
  plate_number: '',
  status: ''
})

const actionForm = reactive({
  plate_number: '',
  gate_id: 'Gate-N1'
})

// 动态校验规则 (根据是否勾选无牌车，决定是否正则校验)
const entryRules = computed(() => {
  return {
    plate_number: [
      { required: true, message: '请输入车牌号', trigger: 'blur' },
      { 
        validator: (rule, value, callback) => {
          // 如果勾选了“无牌/临时”，则跳过正则校验
          if (isUnlicensed.value) {
            return callback()
          }
          if (!validatePlate(value)) {
            return callback(new Error('车牌不符合 GB 3648 标准'))
          }
          callback()
        }, 
        trigger: 'blur' 
      }
    ]
  }
})

// --- 方法 ---

const loadData = async () => {
  loading.value = true
  try {
    const res = await getParkingList(queryParams)
    tableData.value = res.data || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

// 模拟入场
const openEntryDialog = () => {
  actionForm.plate_number = ''
  actionForm.gate_id = 'Gate-N1'
  isUnlicensed.value = false // 重置状态
  entryVisible.value = true
}

const handleEntrySubmit = async () => {
  if (!entryFormRef.value) return
  
  // 使用表单校验
  entryFormRef.value.validate(async (valid) => {
    if (valid) {
      try {
        const res = await vehicleEntry(actionForm)
        ElNotification({
          title: '入场成功',
          message: `车牌: ${actionForm.plate_number} | 类型: ${res.vehicle_type}`,
          type: 'success',
        })
        entryVisible.value = false
        loadData()
      } catch (err) { }
    }
  })
}

// 模拟出场
const openExitDialog = () => {
  actionForm.plate_number = ''
  actionForm.gate_id = 'Gate-N2'
  exitVisible.value = true
}

// 处理出场与支付闭环
const handleExitSubmit = async () => {
  if(!actionForm.plate_number) return ElMessage.warning('请输入车牌')
  try {
    const res = await vehicleExit(actionForm)
    
    // 判断是否需要缴费
    if (res.need_pay) {
      ElMessageBox.confirm(
        `停车时长: ${res.duration_min}分钟 \n 应收金额: ￥${res.amount}`, 
        '需要缴费', 
        {
          confirmButtonText: '模拟支付完成',
          cancelButtonText: '取消',
          type: 'warning',
          center: true
        }
      ).then(async () => {
        // 用户确认支付 -> 调用后端支付接口
        await payExit(actionForm)
        
        ElMessage.success('支付成功，已抬杆')
        exitVisible.value = false // 关闭弹窗
        loadData() // 刷新列表，状态变更为已出场
      }).catch(() => {
        ElMessage.info('已取消支付')
      })

    } else {
      // 免费放行
      ElNotification({
        title: '出场成功',
        message: `一路顺风 | 费用: 0元`,
        type: 'success',
      })
      exitVisible.value = false
      loadData()
    }
  } catch (err) {
  }
}

// 格式化时间 (YYYY-MM-DD HH:mm:ss)
const formatTime = (timeStr) => {
  if (!timeStr) return '-'
  const date = new Date(timeStr)
  if (isNaN(date.getTime())) return timeStr
  const y = date.getFullYear()
  const m = (date.getMonth() + 1).toString().padStart(2, '0')
  const d = date.getDate().toString().padStart(2, '0')
  const hh = date.getHours().toString().padStart(2, '0')
  const mm = date.getMinutes().toString().padStart(2, '0')
  const ss = date.getSeconds().toString().padStart(2, '0')
  return `${y}-${m}-${d} ${hh}:${mm}:${ss}`
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.page-container {
  padding: 20px;
}
.search-box {
  margin-bottom: 20px;
}
.simulator-box {
  margin-top: 15px;
  padding-top: 15px;
  border-top: 1px dashed #eee;
}
.sim-label {
  font-weight: bold;
  margin-right: 10px;
  color: #333;
}
.pagination-box {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>