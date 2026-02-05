<template>
  <div class="page-container">
    <el-card class="search-card">
      <el-form :inline="true" :model="queryParams">
        <el-form-item label="车牌号">
          <el-input v-model="queryParams.plate_number" placeholder="请输入车牌号" clearable @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="类型">
          <el-select v-model="queryParams.category" placeholder="全部类型" clearable style="width: 150px">
            <el-option label="临时车" value="1" />
            <el-option label="月租车" value="2" />
            <el-option label="白名单" value="3" />
            <el-option label="黑名单" value="4" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button type="success" @click="handleAdd">新增车辆</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card class="table-card" style="margin-top: 20px;">
      <el-table v-loading="loading" :data="tableData" border style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" align="center" />
        
        <el-table-column prop="plate_number" label="车牌号" width="140" align="center">
          <template #default="scope">
            <div :class="['plate-badge', `plate-${getPlateColor(scope.row.plate_number)}`]">
              {{ scope.row.plate_number }}
            </div>
          </template>
        </el-table-column>
        
        <el-table-column prop="category" label="车辆类型" width="100" align="center">
          <template #default="scope">
            <el-tag :type="getCategoryTag(scope.row.category)">
              {{ getCategoryName(scope.row.category) }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="当前状态" width="120" align="center">
          <template #default="scope">
            <div v-if="scope.row.category === 2">
              <el-tag v-if="isExpired(scope.row.end_date)" type="danger" effect="dark">
                已过期
              </el-tag>
              <el-tag v-else type="success" effect="plain">
                有效期内
              </el-tag>
            </div>
            <div v-else-if="scope.row.category === 4">
              <el-tag type="danger">禁止入内</el-tag>
            </div>
            <div v-else>
               <el-tag type="info">正常</el-tag>
            </div>
          </template>
        </el-table-column>

        <el-table-column prop="owner_name" label="车主姓名" width="120" align="center" />
        <el-table-column prop="owner_phone" label="联系电话" width="150" align="center" />
        
        <el-table-column label="有效期" min-width="220" align="center">
          <template #default="scope">
            <span v-if="scope.row.category === 2">
              {{ formatDate(scope.row.start_date) }} 至 
              <span :style="isExpired(scope.row.end_date) ? 'color: red; font-weight: bold' : ''">
                {{ formatDate(scope.row.end_date) }}
              </span>
            </span>
            <span v-else>-</span>
          </template>
        </el-table-column>

        <el-table-column prop="remark" label="备注" />

        <el-table-column label="操作" width="180" align="center">
          <template #default="scope">
            <el-button link type="primary" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button link type="danger" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div style="margin-top: 20px; text-align: right;">
        <el-pagination
          v-model:current-page="queryParams.page"
          v-model:page-size="queryParams.page_size"
          :total="total"
          :page-sizes="[10, 20, 50]"
          layout="total, sizes, prev, pager, next"
          @size-change="getList"
          @current-change="getList"
        />
      </div>
    </el-card>

    <el-dialog :title="dialogTitle" v-model="dialogVisible" width="500px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item label="车牌号" prop="plate_number">
          <el-input v-model="form.plate_number" placeholder="如：京A88888" />
        </el-form-item>
        
        <el-form-item label="车辆类型" prop="category">
          <el-radio-group v-model="form.category">
            <el-radio :label="1">临时车</el-radio>
            <el-radio :label="2">月租车</el-radio>
            <el-radio :label="3">白名单</el-radio>
            <el-radio :label="4">黑名单</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-form-item label="车主姓名">
          <el-input v-model="form.owner_name" />
        </el-form-item>
        
        <el-form-item label="联系电话">
          <el-input v-model="form.owner_phone" />
        </el-form-item>

        <div v-if="form.category === 2">
          <el-form-item label="开始日期">
            <el-date-picker v-model="form.start_date" type="date" placeholder="选择开始日期" value-format="YYYY-MM-DDTHH:mm:ssZ"/>
          </el-form-item>
          <el-form-item label="结束日期">
             <el-date-picker v-model="form.end_date" type="date" placeholder="选择结束日期" value-format="YYYY-MM-DDTHH:mm:ssZ"/>
          </el-form-item>
        </div>

        <el-form-item label="备注">
          <el-input type="textarea" v-model="form.remark" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取 消</el-button>
        <el-button type="primary" @click="submitForm">确 定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { getVehicleList, addVehicle, updateVehicle, deleteVehicle } from '../../api/vehicle'
import { ElMessage, ElMessageBox } from 'element-plus'
import { validatePlate, getPlateColor } from '../../utils/plate' // 引入工具类

// --- 状态定义 ---
const loading = ref(false)
const tableData = ref([])
const total = ref(0)
const dialogVisible = ref(false)
const dialogTitle = ref('')
const formRef = ref(null)

// 查询参数
const queryParams = reactive({
  page: 1,
  page_size: 10,
  plate_number: '',
  category: ''
})

// 表单数据
const form = reactive({
  id: undefined,
  plate_number: '',
  category: 1,
  owner_name: '',
  owner_phone: '',
  start_date: null,
  end_date: null,
  remark: ''
})

// 自定义校验规则
const validatePlateRule = (rule, value, callback) => {
  if (!value) {
    return callback(new Error('请输入车牌号'))
  }
  if (!validatePlate(value)) {
    return callback(new Error('车牌格式不符合 GB 3648 标准'))
  }
  callback()
}

// 表单验证规则
const rules = {
  plate_number: [{ required: true, validator: validatePlateRule, trigger: 'blur' }],
  category: [{ required: true, message: '请选择类型', trigger: 'change' }]
}

// --- 方法 ---

// 获取列表
const getList = async () => {
  loading.value = true
  try {
    const res = await getVehicleList(queryParams)
    tableData.value = res.data || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

// 搜索
const handleSearch = () => {
  queryParams.page = 1
  getList()
}

// 重置表单
const resetForm = () => {
  form.id = undefined
  form.plate_number = ''
  form.category = 1
  form.owner_name = ''
  form.owner_phone = ''
  form.start_date = null
  form.end_date = null
  form.remark = ''
}

// 点击新增
const handleAdd = () => {
  resetForm()
  dialogTitle.value = '新增车辆'
  dialogVisible.value = true
}

// 点击编辑
const handleEdit = (row) => {
  resetForm()
  dialogTitle.value = '编辑车辆'
  Object.assign(form, row)
  dialogVisible.value = true
}

// 提交表单
const submitForm = () => {
  formRef.value.validate(async (valid) => {
    if (valid) {
      if (form.id) {
        await updateVehicle(form.id, form)
        ElMessage.success('修改成功')
      } else {
        await addVehicle(form)
        ElMessage.success('新增成功')
      }
      dialogVisible.value = false
      getList()
    }
  })
}

// 删除
const handleDelete = (row) => {
  ElMessageBox.confirm('确认删除该车辆档案吗?', '警告', {
    type: 'warning'
  }).then(async () => {
    await deleteVehicle(row.id)
    ElMessage.success('删除成功')
    getList()
  })
}

// --- 辅助函数 ---
const getCategoryName = (type) => {
  const map = { 1: '临时车', 2: '月租车', 3: '白名单', 4: '黑名单' }
  return map[type] || '未知'
}

const getCategoryTag = (type) => {
  const map = { 1: 'info', 2: 'primary', 3: 'success', 4: 'danger' }
  return map[type] || ''
}

const formatDate = (str) => {
  if (!str) return ''
  return str.split('T')[0]
}

const isExpired = (endDateStr) => {
  if (!endDateStr) return false
  const end = new Date(endDateStr)
  const now = new Date()
  return end < now
}

// 初始化
onMounted(() => {
  getList()
})
</script>

<style scoped>
.page-container {
  padding: 20px;
}
</style>