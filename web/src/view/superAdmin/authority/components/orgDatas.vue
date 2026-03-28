<template>
  <div>
    <div class="sticky top-0.5 z-10 my-4 flex justify-between">
      <el-button type="primary" @click="sync">同步角色</el-button>
      <el-button type="primary" @click="authDataEnter">确 定</el-button>
    </div>
    <div>
      <el-radio-group v-model="authorityType">
        <el-radio :label="0">无数据权限</el-radio>
        <el-radio :label="1">仅自己</el-radio>
        <el-radio :label="2">仅当前组织</el-radio>
        <el-radio :label="3">当前组织及以下</el-radio>
        <el-radio :label="4">所有</el-radio>
      </el-radio-group>
    </div>
  </div>
</template>

<script setup>
import { setDataAuthority, syncAuthority, getAuthority } from '@/api/org'
import { ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

defineOptions({
  name: 'OrgDatas'
})

const props = defineProps({
  row: {
    default: function() {
      return {}
    },
    type: Object
  }
})

const authorityType = ref(0)

const init = async() => {
  const res = await getAuthority()
  if (res.code === 0) {
    const data = res.data.find(item => item.authorityID === props.row.authorityId)
    if (data) {
      authorityType.value = data.authorityType
    }
  }
}

watch(() => props.row.authorityId, () => {
  init()
}, { immediate: true })

const sync = async() => {
  const res = await syncAuthority()
  if (res.code === 0) {
    ElMessage.success('同步成功')
    init()
  }
}

const authDataEnter = async() => {
  const res = await setDataAuthority({
    authorityID: props.row.authorityId,
    authorityType: authorityType.value
  })
  if (res.code === 0) {
    ElMessage.success('设置成功')
  }
}

defineExpose({
  enterAndNext: authDataEnter
})
</script>
