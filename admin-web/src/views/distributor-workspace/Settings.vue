<template>
  <div class="distributor-settings">
    <el-card shadow="hover">
      <template #header>
        <span class="card-title">个人信息</span>
      </template>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="分销编码">{{ userInfo.distributor_code }}</el-descriptions-item>
        <el-descriptions-item label="入驻类型">
          {{ userInfo.distributor_type === 'personal' ? '个人' : '企业' }}
        </el-descriptions-item>
        <el-descriptions-item label="分销等级">
          <el-tag :type="userInfo.grade === 'senior' ? 'warning' : 'info'" size="small">
            {{ userInfo.grade === 'senior' ? '高级分销商' : '普通分销商' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="分销层级">
          {{ userInfo.distributor_level === 1 ? '一级分销商' : '二级分销商' }}
        </el-descriptions-item>
        <el-descriptions-item label="真实姓名">{{ userInfo.real_name }}</el-descriptions-item>
        <el-descriptions-item label="手机号">{{ userInfo.phone }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="statusTag(userInfo.status)" size="small">
            {{ statusName(userInfo.status) }}
          </el-tag>
        </el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useDistributorStore } from '@/stores/distributor'

const distributorStore = useDistributorStore()
const userInfo = computed(() => distributorStore.userInfo || {} as any)

function statusTag(status: string): string {
  const map: Record<string, string> = {
    active: 'success', frozen: 'warning', pending: 'info', cancelled: 'danger', deactivated: 'info',
  }
  return map[status] || 'info'
}

function statusName(status: string): string {
  const map: Record<string, string> = {
    active: '正常', frozen: '冻结', pending: '待激活', cancelled: '已注销', deactivated: '已停用',
  }
  return map[status] || status
}
</script>

<style scoped>
.distributor-settings {
  max-width: 800px;
}

.card-title {
  font-size: 16px;
  font-weight: 700;
  color: #1e293b;
}
</style>
