<template>
  <div class="page-container">
    <el-card class="top-card">
      <div class="header-box">
        <span class="title">计费引擎配置</span>
        <el-button type="primary" @click="openAddDialog">
          <el-icon><Plus /></el-icon> 新增计费规则
        </el-button>
      </div>
      <el-alert 
        title="提示：系统默认使用标记为 '默认' 的规则进行计费。新增规则时如勾选默认，旧规则将自动失效。" 
        type="info" 
        show-icon 
        :closable="false"
        style="margin-top: 15px;"
      />
    </el-card>

    <el-card class="table-card">
      <el-table :data="tableData" border stripe v-loading="loading">
        <el-table-column prop="ID" label="ID" width="60" align="center" />
        <el-table-column prop="Name" label="规则名称" min-width="120" />
        
        <el-table-column label="状态" width="100" align="center">
          <template #default="scope">
            <el-tag v-if="scope.row.IsDefault" type="success" effect="dark">当前生效</el-tag>
            <el-tag v-else type="info">备用</el-tag>
          </template>
        </el-table-column>

        <el-table-column label="免费时长" width="100" align="center">
          <template #default="scope">
            {{ scope.row.FreeTime }} 分钟
          </template>
        </el-table-column>

        <el-table-column label="首段计费" width="180">
          <template #default="scope">
            <span style="font-weight: bold;">{{ scope.row.BasePrice }}元</span> 
            / {{ scope.row.BaseTime }}分钟
          </template>
        </el-table-column>

        <el-table-column label="后续计费" width="180">
          <template #default="scope">
            <span style="font-weight: bold;">{{ scope.row.UnitPrice }}元</span> 
            / {{ scope.row.UnitTime }}分钟
          </template>
        </el-table-column>

        <el-table-column label="24h封顶" width="120">
          <template #default="scope">
            <span v-if="scope.row.DailyCap > 0" style="color: #f56c6c">{{ scope.row.DailyCap }} 元</span>
            <span v-else>不封顶</span>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog title="配置新规则" v-model="dialogVisible" width="600px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="140px">
        
        <el-divider content-position="left">基础信息</el-divider>
        <el-form-item label="规则名称" prop="name">
          <el-input v-model="form.name" placeholder="例如：2024年标准收费" />
        </el-form-item>
        <el-form-item label="设为默认" prop="is_default">
          <el-switch v-model="form.is_default" active-text="立即启用" />
        </el-form-item>
        <el-form-item label="免费时长(分钟)" prop="free_time">
          <el-input-number v-model="form.free_time" :min="0" />
        </el-form-item>

        <el-divider content-position="left">首段计费 (起步价)</el-divider>
        <el-form-item label="首段时长(分钟)" prop="base_time">
          <el-input-number v-model="form.base_time" :min="1" />
        </el-form-item>
        <el-form-item label="首段金额(元)" prop="base_price">
          <el-input-number v-model="form.base_price" :min="0" :precision="2" />
        </el-form-item>

        <el-divider content-position="left">后续计费 (超出后)</el-divider>
        <el-form-item label="单位时长(分钟)" prop="unit_time">
          <el-input-number v-model="form.unit_time" :min="1" />
        </el-form-item>
        <el-form-item label="单位金额(元)" prop="unit_price">
          <el-input-number v-model="form.unit_price" :min="0" :precision="2" />
        </el-form-item>

        <el-divider content-position="left">封顶限制</el-divider>
        <el-form-item label="每日封顶(元)">
          <el-input-number v-model="form.daily_cap" :min="0" :precision="2" />
          <div class="tips">0 表示不封顶</div>
        </el-form-item>

      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm">保存并应用</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { getRuleList, addRule } from '../../api/rule'
import { ElMessage } from 'element-plus'

// --- 状态 ---
const loading = ref(false)
const tableData = ref([])
const dialogVisible = ref(false)
const formRef = ref(null)

// 表单数据 (注意字段名要和 Go 后端 struct 对应的 json tag 一致)
const form = reactive({
  name: '',
  is_default: true,
  free_time: 15,    // 默认15分钟免费
  base_time: 60,    // 首小时
  base_price: 5.0,  // 5元
  unit_time: 30,    // 之后每30分钟
  unit_price: 2.0,  // 2元
  daily_cap: 0.0
})

const rules = {
  name: [{ required: true, message: '请输入规则名称', trigger: 'blur' }],
  base_time: [{ required: true, message: '必填', trigger: 'blur' }],
  unit_time: [{ required: true, message: '必填', trigger: 'blur' }]
}

// --- 方法 ---
const loadData = async () => {
  loading.value = true
  try {
    const res = await getRuleList()
    // 后端返回结构: { data: [...] }
    tableData.value = res.data || []
  } finally {
    loading.value = false
  }
}

const openAddDialog = () => {
  // 重置为默认值
  form.name = ''
  form.is_default = true
  form.free_time = 15
  form.base_time = 60
  form.base_price = 5.0
  form.unit_time = 30
  form.unit_price = 2.0
  form.daily_cap = 0.0
  
  dialogVisible.value = true
}

const submitForm = () => {
  formRef.value.validate(async (valid) => {
    if (valid) {
      await addRule(form)
      ElMessage.success('规则配置成功')
      dialogVisible.value = false
      loadData()
    }
  })
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.page-container {
  padding: 20px;
}
.header-box {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.title {
  font-size: 18px;
  font-weight: bold;
}
.table-card {
  margin-top: 20px;
}
.tips {
  font-size: 12px;
  color: #999;
  margin-left: 10px;
}
</style>