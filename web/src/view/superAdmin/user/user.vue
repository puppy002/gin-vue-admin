<template>
  <div class="p-4">
    <warning-bar title="注：右上角头像下拉可切换角色" />
    <div class="gva-user-box">
       <div class="gva-user-box-left"> 
              <div class="toolbar">
          <el-button
            type="primary"
            @click="addOrg(0)"
          >新增组织</el-button>
        </div>
        <div class="tree-body">
          <el-tree
            ref="treeRef"
            :data="[treeData]"
            default-expand-all
            node-key="ID"
            :props="defaultProps"
            :expand-on-click-node="false"
            highlight-current
            @current-change="getNowOrg"
          >
            <template #default="{ node ,data }">
              <span class="tree-body-tree-node">
                <el-tooltip
                  class="box-item"
                  effect="dark"
                  :show-after="600"
                  :content="node.label"
                  placement="top-start"
                >
                  <span class="tree-body-tree-node-label">{{ node.label }}</span>
                </el-tooltip>
                <span>
                  <el-dropdown>
                    <span class="el-more-filled">
                      <el-icon><more-filled /></el-icon>
                    </span>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item  @click="addOrg(data.ID)">
                          <el-icon><Plus /></el-icon>
                          新增子组织</el-dropdown-item>
                        <el-dropdown-item :disabled="data.ID === 0" @click="editOrg(data)">
                          <el-icon><CirclePlus /></el-icon>
                          编辑组织</el-dropdown-item>
                        <el-dropdown-item :disabled="data.ID === 0" @click="deleteOrg(data)">
                          <el-icon><Delete /></el-icon>
                          删除组织</el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </span>
              </span>
            </template>
          </el-tree>
        </div>
       </div>
   
     <div class="gva-user-box-right">
          <div class="gva-search-box">
      <el-form ref="searchForm" :inline="true" :model="searchInfo">
        <el-form-item label="用户名">
          <el-input v-model="searchInfo.username" placeholder="用户名" />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="searchInfo.nickname" placeholder="昵称" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="searchInfo.phone" placeholder="手机号" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="searchInfo.email" placeholder="邮箱" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" icon="search" @click="onSubmit">
            查询
          </el-button>
          <el-button icon="refresh" @click="onReset"> 重置 </el-button>
        </el-form-item>
      </el-form>
    </div>
    <div class="gva-table-box">
      <div class="gva-btn-list">
        <el-button type="primary" icon="plus" @click="addUser"
          >新增用户</el-button
        >
      </div>
      <el-table :data="tableData" row-key="ID" :default-sort="{ prop: 'ID', order: 'descending' }" @sort-change="sortChange">
        <el-table-column align="left" label="头像" min-width="75">
          <template #default="scope">
            <CustomPic style="margin-top: 8px" :pic-src="scope.row.headerImg" />
          </template>
        </el-table-column>
        <el-table-column align="left" label="ID" min-width="50" prop="ID" sortable="custom" />
        <el-table-column
          align="left"
          label="用户名"
          min-width="150"
          prop="userName"
        />
        <el-table-column
          align="left"
          label="昵称"
          min-width="150"
          prop="nickName"
        />
        <el-table-column
          align="left"
          label="手机号"
          min-width="180"
          prop="phone"
        />
        <el-table-column
          align="left"
          label="邮箱"
          min-width="180"
          prop="email"
        />
        <el-table-column align="left" label="用户角色" min-width="200">
          <template #default="scope">
            <el-cascader
              v-model="scope.row.authorityIds"
              :options="authOptions"
              :show-all-levels="false"
              collapse-tags
              :props="{
                multiple: true,
                checkStrictly: true,
                label: 'authorityName',
                value: 'authorityId',
                disabled: 'disabled',
                emitPath: false
              }"
              :clearable="false"
              @visible-change="
                (flag) => {
                  changeAuthority(scope.row, flag, 0)
                }
              "
              @remove-tag="
                (removeAuth) => {
                  changeAuthority(scope.row, false, removeAuth)
                }
              "
            />
          </template>
        </el-table-column>
        <el-table-column align="left" label="用户组织" min-width="200">
          <template #default="scope">
            <el-cascader
              v-model="scope.row.organizationIds"
              :options="[treeData]"
              :show-all-levels="false"
              collapse-tags
              :props="{
                multiple: true,
                checkStrictly: true,
                label: 'name',
                value: 'ID',
                disabled: 'disabled',
                emitPath: false,
                children: 'childrens'
              }"
              :clearable="false"
              @visible-change="
                (flag) => {
                  changeOrganization(scope.row, flag, 0)
                }
              "
              @remove-tag="
                (removeOrg) => {
                  changeOrganization(scope.row, false, removeOrg)
                }
              "
            />
          </template>
        </el-table-column>
        <el-table-column align="left" label="启用" min-width="150">
          <template #default="scope">
            <el-switch
              v-model="scope.row.enable"
              inline-prompt
              :active-value="1"
              :inactive-value="2"
              @change="
                () => {
                  switchEnable(scope.row)
                }
              "
            />
          </template>
        </el-table-column>

        <el-table-column label="操作" :min-width="appStore.operateMinWith" fixed="right">
          <template #default="scope">
            <el-button
              type="primary"
              link
              icon="delete"
              @click="deleteUserFunc(scope.row)"
              >删除</el-button
            >
            <el-button
              type="primary"
              link
              icon="edit"
              @click="openEdit(scope.row)"
              >编辑</el-button
            >
            <el-button
              type="primary"
              link
              icon="magic-stick"
              @click="resetPasswordFunc(scope.row)"
              >重置密码</el-button
            >
          </template>
        </el-table-column>
      </el-table>
      <div class="gva-pagination">
        <el-pagination
          :current-page="page"
          :page-size="pageSize"
          :page-sizes="[10, 30, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @current-change="handleCurrentChange"
          @size-change="handleSizeChange"
        />
      </div>
    </div>

     </div>
      </div>
    <!-- 重置密码对话框 -->
    <el-dialog
      v-model="resetPwdDialog"
      title="重置密码"
      width="500px"
      :close-on-click-modal="false"
      :close-on-press-escape="false"
    >
      <el-form :model="resetPwdInfo" ref="resetPwdForm" label-width="100px">
        <el-form-item label="用户账号">
          <el-input v-model="resetPwdInfo.userName" disabled />
        </el-form-item>
        <el-form-item label="用户昵称">
          <el-input v-model="resetPwdInfo.nickName" disabled />
        </el-form-item>
        <el-form-item label="新密码">
          <div class="flex w-full">
            <el-input class="flex-1" v-model="resetPwdInfo.password" placeholder="请输入新密码" show-password />
            <el-button type="primary" @click="generateRandomPassword" style="margin-left: 10px">
              生成随机密码
            </el-button>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="closeResetPwdDialog">取 消</el-button>
          <el-button type="primary" @click="confirmResetPassword">确 定</el-button>
        </div>
      </template>
    </el-dialog>

    <el-drawer
      v-model="addUserDialog"
      :size="appStore.drawerSize"
      :show-close="false"
    >
      <template #header>
        <div class="flex justify-between items-center">
          <span class="text-lg">用户</span>
          <div>
            <el-button @click="closeAddUserDialog">取 消</el-button>
            <el-button type="primary" @click="enterAddUserDialog"
              >确 定</el-button
            >
          </div>
        </div>
      </template>

      <el-form
        ref="userForm"
        :rules="rules"
        :model="userInfo"
        label-width="80px"
      >
        <el-form-item
          v-if="dialogFlag === 'add'"
          label="用户名"
          prop="userName"
        >
          <el-input v-model="userInfo.userName" />
        </el-form-item>
        <el-form-item v-if="dialogFlag === 'add'" label="密码" prop="password">
          <el-input v-model="userInfo.password" />
        </el-form-item>
        <el-form-item label="昵称" prop="nickName">
          <el-input v-model="userInfo.nickName" />
        </el-form-item>
        <el-form-item label="手机号" prop="phone">
          <el-input v-model="userInfo.phone" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="userInfo.email" />
        </el-form-item>
        <el-form-item label="用户角色" prop="authorityId">
          <el-cascader
            v-model="userInfo.authorityIds"
            style="width: 100%"
            :options="authOptions"
            :show-all-levels="false"
            :props="{
              multiple: true,
              checkStrictly: true,
              label: 'authorityName',
              value: 'authorityId',
              disabled: 'disabled',
              emitPath: false
            }"
            :clearable="false"
          />
        </el-form-item>
        <el-form-item label="用户组织" prop="sysOrgId">
          <el-cascader
              v-model="userInfo.organizationIds"
               style="width: 100%"
              :options="[treeData]"
              :show-all-levels="false"
              collapse-tags
              :props="{
                multiple: true,
                checkStrictly: true,
                label: 'name',
                value: 'ID',
                disabled: 'disabled',
                emitPath: false,
                children: 'childrens'
              }"
              :clearable="false"
            />
        </el-form-item>
        <el-form-item label="启用" prop="disabled">
          <el-switch
            v-model="userInfo.enable"
            inline-prompt
            :active-value="1"
            :inactive-value="2"
          />
        </el-form-item>
        <el-form-item label="头像" label-width="80px">
          <SelectImage v-model="userInfo.headerImg" />
        </el-form-item>
      </el-form>
    </el-drawer>
    <el-dialog
      v-model="orgDialog"
      :before-close="orgClear"
      title="组织管理"
    >
      <el-form
        :model="orgForm"
        label-width="120px"
      >
        <el-form-item label="父组织">
          <el-tree-select
            v-model="orgForm.parentID"
            :data="[treeData]"
            check-strictly
            :props="defaultProps"
            :render-after-expand="false"
          />
        </el-form-item>
        <el-form-item label="组织名称">
          <el-input v-model="orgForm.name" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="orgClear">取消</el-button>
        <el-button
          type="primary"
          @click="orgEnter"
        >确认</el-button>
      </template>
    </el-dialog>

     </div>
</template>

<script setup>
   import { getAuthorityList } from '@/api/authority'
  import CustomPic from '@/components/customPic/index.vue'
    import WarningBar from '@/components/warningBar/warningBar.vue'
  import { setUserInfo, resetPassword, getUserList, setUserAuthorities, register, deleteUser, createUserOrgs, deleteUserOrgs } from '@/api/user'
  import { createOrganization,deleteOrganization,getOrganizationTree,updateOrganization,findOrganization} from '@/api/org'
  import { nextTick, ref, watch } from 'vue'
  import { ElMessage, ElMessageBox } from 'element-plus'
  import SelectImage from '@/components/selectImage/selectImage.vue'
  import { useAppStore } from "@/pinia";
  import { toSQLLine } from '@/utils/stringFun'

  defineOptions({
    name: 'User'
  })

  const appStore = useAppStore()

  const searchInfo = ref({
    username: '',
    nickname: '',
    phone: '',
    email: ''
  })

  const onSubmit = () => {
    page.value = 1
    getTableData()
  }

  const onReset = () => {
    searchInfo.value = {
      username: '',
      nickname: '',
      phone: '',
      email: ''
    }
    orderKey.value = 'id'
    desc.value = true
    getTableData()
  }
  // 初始化相关
  const setAuthorityOptions = (AuthorityData, optionsData) => {
    AuthorityData &&
      AuthorityData.forEach((item) => {
        if (item.children && item.children.length) {
          const option = {
            authorityId: item.authorityId,
            authorityName: item.authorityName,
            children: []
          }
          setAuthorityOptions(item.children, option.children)
          optionsData.push(option)
        } else {
          const option = {
            authorityId: item.authorityId,
            authorityName: item.authorityName
          }
          optionsData.push(option)
        }
      })
  }

  const page = ref(1)
  const total = ref(0)
  const pageSize = ref(10)
  const tableData = ref([])
  const orderKey = ref('id')
  const desc = ref(true)

  const sortChange = ({ prop, order }) => {
    if (prop) {
      orderKey.value = prop === 'ID' ? 'id' : toSQLLine(prop)
      desc.value = order === 'descending'
    }
    getTableData()
  }
  // 分页
  const handleSizeChange = (val) => {
    pageSize.value = val
    getTableData()
  }

  const handleCurrentChange = (val) => {
    page.value = val
    getTableData()
  }

  // 查询
  const getTableData = async () => {
    const table = await getUserList({
      page: page.value,
      pageSize: pageSize.value,
      orderKey: orderKey.value,
      desc: desc.value,
      ...searchInfo.value,
      sysOrgId: currentOrg.value,
    })
    if (table.code === 0) {
      tableData.value = table.data.list
      total.value = table.data.total
      page.value = table.data.page
      pageSize.value = table.data.pageSize
    }
  }

  watch(
    () => tableData.value,
    () => {
      setAuthorityIds()
      setOrganizationIds()
    }
  )

  const authOptions = ref([])
  const setOptions = (authData) => {
    authOptions.value = []
    setAuthorityOptions(authData, authOptions.value)
  }

  
//初始化
  const init = async () => {
    getTableData()
    const res = await getAuthorityList()
    setOptions(res.data)
  }

  init()
  // 重置密码对话框相关
  const resetPwdDialog = ref(false)
  const resetPwdForm = ref(null)
  const resetPwdInfo = ref({
    ID: '',
    userName: '',
    nickName: '',
    password: ''
  })

  // 生成随机密码
  const generateRandomPassword = () => {
    const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*'
    let password = ''
    for (let i = 0; i < 12; i++) {
      password += chars.charAt(Math.floor(Math.random() * chars.length))
    }
    resetPwdInfo.value.password = password
    // 复制到剪贴板
    navigator.clipboard.writeText(password).then(() => {
      ElMessage({
        type: 'success',
        message: '密码已复制到剪贴板'
      })
    }).catch(() => {
      ElMessage({
        type: 'error',
        message: '复制失败，请手动复制'
      })
    })
  }

  // 打开重置密码对话框
  const resetPasswordFunc = (row) => {
    resetPwdInfo.value.ID = row.ID
    resetPwdInfo.value.userName = row.userName
    resetPwdInfo.value.nickName = row.nickName
    resetPwdInfo.value.password = ''
    resetPwdDialog.value = true
  }

  // 确认重置密码
  const confirmResetPassword = async () => {
    if (!resetPwdInfo.value.password) {
      ElMessage({
        type: 'warning',
        message: '请输入或生成密码'
      })
      return
    }

    const res = await resetPassword({
      ID: resetPwdInfo.value.ID,
      password: resetPwdInfo.value.password
    })

    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: res.msg || '密码重置成功'
      })
      resetPwdDialog.value = false
    } else {
      ElMessage({
        type: 'error',
        message: res.msg || '密码重置失败'
      })
    }
  }

  // 关闭重置密码对话框
  const closeResetPwdDialog = () => {
    resetPwdInfo.value.password = ''
    resetPwdDialog.value = false
  }
  const setAuthorityIds = () => {
    tableData.value &&
      tableData.value.forEach((user) => {
        user.authorityIds =
          user.authorities &&
          user.authorities.map((i) => {
            return i.authorityId
          })
      })
  }

  const setOrganizationIds = () => {
    tableData.value &&
      tableData.value.forEach((user) => {
        user.organizationIds =
          user.sysOrgs &&
          user.sysOrgs.map((i) => {
            return i.ID
          })
      })
  }

  const deleteUserFunc = async (row) => {
    ElMessageBox.confirm('确定要删除吗?', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }).then(async () => {
      const res = await deleteUser({ id: row.ID })
      if (res.code === 0) {
        ElMessage.success('删除成功')
        await getTableData()
      }
    })
  }

  // 弹窗相关
  const userInfo = ref({
    userName: '',
    password: '',
    nickName: '',
    headerImg: '',
    authorityId: '',
    authorityIds: [],
    sysOrgId: '',
    organizationIds: [],
    enable: 1
  })

  const rules = ref({
    userName: [
      { required: true, message: '请输入用户名', trigger: 'blur' },
      { min: 5, message: '最低5位字符', trigger: 'blur' }
    ],
    password: [
      { required: true, message: '请输入用户密码', trigger: 'blur' },
      { min: 6, message: '最低6位字符', trigger: 'blur' }
    ],
    nickName: [{ required: true, message: '请输入用户昵称', trigger: 'blur' }],
    phone: [
      {
        pattern: /^1([38][0-9]|4[014-9]|[59][0-35-9]|6[2567]|7[0-8])\d{8}$/,
        message: '请输入合法手机号',
        trigger: 'blur'
      }
    ],
    email: [
      {
        pattern: /^([0-9A-Za-z\-_.]+)@([0-9a-z]+\.[a-z]{2,3}(\.[a-z]{2})?)$/g,
        message: '请输入正确的邮箱',
        trigger: 'blur'
      }
    ],
    authorityId: [
      { required: true, message: '请选择用户角色', trigger: 'blur' }
    ]
  })
  const userForm = ref(null)
  const enterAddUserDialog = async () => {
    userInfo.value.authorityId = userInfo.value.authorityIds[0]
    userInfo.value.sysOrgId = userInfo.value.organizationIds[0] || 0
    userForm.value.validate(async (valid) => {
      if (valid) {
        const req = {
          ...userInfo.value
        }
        if (dialogFlag.value === 'add') {
          const res = await register(req)
          if (res.code === 0) {
            if (userInfo.value.organizationIds && userInfo.value.organizationIds.length > 0) {
              await createUserOrgs({
                sysUserID: res.data.user.ID,
                orgIDs: userInfo.value.organizationIds
              })
            }
            ElMessage({ type: 'success', message: '创建成功' })
            await getTableData()
            closeAddUserDialog()
          }
        }
        if (dialogFlag.value === 'edit') {
          const res = await setUserInfo(req)
          if (res.code === 0) {
            ElMessage({ type: 'success', message: '编辑成功' })
            await getTableData()
            closeAddUserDialog()
          }
        }
      }
    })
  }

  const addUserDialog = ref(false)
  const closeAddUserDialog = () => {
    userForm.value.resetFields()
    userInfo.value.headerImg = ''
    userInfo.value.authorityIds = []
    userInfo.value.organizationIds = []
    addUserDialog.value = false
  }

  const dialogFlag = ref('add')

  const addUser = () => {
    dialogFlag.value = 'add'
    userInfo.value = {
      userName: '',
      password: '',
      nickName: '',
      headerImg: '',
      authorityId: '',
      authorityIds: [],
      organizationIds: [],
      enable: 1
    }
    addUserDialog.value = true
  }

  const tempAuth = {}
  const changeAuthority = async (row, flag, removeAuth) => {
    if (!row.ID) return
    if (flag) {
      if (!removeAuth) {
        tempAuth[row.ID] = [...row.authorityIds]
      }
      return
    }
    await nextTick()
    const res = await setUserAuthorities({
      ID: row.ID,
      authorityIds: row.authorityIds
    })
    if (res.code === 0) {
      ElMessage({ type: 'success', message: '角色设置成功' })
    } else {
      if (!removeAuth) {
        row.authorityIds = [...(tempAuth[row.ID] || [])]
        delete tempAuth[row.ID]
      } else {
        row.authorityIds = [removeAuth, ...row.authorityIds]
      }
    }
  }

  //组织变更
  const tempOrg = {}
  const changeOrganization = async (row, flag, removeOrg) => {
    if (!row.ID) return
    if (flag) {
      if (!removeOrg) {
        tempOrg[row.ID] = [...(row.organizationIds || [])]
      }
      return
    }
    await nextTick()
    try {
      // 获取当前用户的组织关联
      const currentOrgs = tempOrg[row.ID] || []
      const newOrgs = row.organizationIds || []
      // 找出需要添加的组织
      const toAdd = newOrgs.filter(id => !currentOrgs.includes(id))
      // 找出需要删除的组织
      const toRemove = currentOrgs.filter(id => !newOrgs.includes(id))
      // 批量添加新的组织关联
      if (toAdd.length > 0) {
        await createUserOrgs({
          sysUserID: row.ID,
          orgIDs: toAdd
        })
      }

      // 批量删除不需要的组织关联
      if (toRemove.length > 0) {
        await deleteUserOrgs({
          sysUserID: row.ID,
          orgIDs: toRemove
        })
      }

      // 更新用户信息
      userInfo.value.organizationIds = [...newOrgs]
      userInfo.value.sysOrgId = userInfo.value.organizationIds[0] || 0
      
      ElMessage({ type: 'success', message: '组织设置成功' })
      await getTableData()
      delete tempOrg[row.ID]
    } catch (error) {
      ElMessage({ type: 'error', message: '组织设置失败' })
      if (!removeOrg) {
        row.organizationIds = [...(tempOrg[row.ID] || [])]
        delete tempOrg[row.ID]
      } else {
        row.organizationIds = [removeOrg, ...row.organizationIds]
      }
    }
  }

  const openEdit = (row) => {
    dialogFlag.value = 'edit'
    userInfo.value = JSON.parse(JSON.stringify(row))
    // 确保 organizationIds 被正确初始化
    if (row.sysOrgs) {
      userInfo.value.organizationIds = row.sysOrgs.map(item => item.ID)
    } else {
      userInfo.value.organizationIds = []
    }
    addUserDialog.value = true
  }

  const switchEnable = async (row) => {
    userInfo.value = JSON.parse(JSON.stringify(row))
    await nextTick()
    const req = {
      ...userInfo.value
    }
    const res = await setUserInfo(req)
    if (res.code === 0) {
      ElMessage({
        type: 'success',
        message: `${req.enable === 2 ? '禁用' : '启用'}成功`
      })
      await getTableData()
      userInfo.value.headerImg = ''
      userInfo.value.authorityIds = []
    }
  }
  const defaultProps = {
  value: 'ID',
  children: 'childrens',
  label: 'name',
}


const currentOrg = ref(0)

const orgDialog = ref(false)
//选中值
const treeRef = ref(null)
// 获取组织树
const treeData = ref({
  ID: 0,
  name: '根组织',
  childrens: []
})

const getOrganizationTreeFunc = async() => {
  const res = await getOrganizationTree()
  if (res.code === 0 && res.data !== null) {
    treeData.value.childrens = res.data
  }else{
 treeData.value.childrens = []
}
  // 默认选中根组织
  nextTick(() => {
    if (treeRef.value) {
      treeRef.value.setCurrentKey(0)
    }
  })
}

getOrganizationTreeFunc()



// 处理组织树节点选择变化
const getNowOrg = (data) => {
  currentOrg.value = data.ID
  // 重新获取用户列表
  getTableData()
}

const orgForm = ref({
  ID: 0,
  parentID: 0,
  name: '',
})

// 组织弹窗操作标记
const orgType = ref('add')

// 新增组织或子组织
const addOrg = (ID) => {
  orgForm.value = {
    ID: 0,
    parentID: ID,
    name: '',
  }
  orgType.value = 'add'
  orgDialog.value = true
}

// 组织弹窗关闭
const orgClear = () => {
  orgForm.value = {
    ID: 0,
    parentID: 0,
    name: '',
  }
  setDisabled([treeData.value], false)
  orgDialog.value = false
}

const setDisabled = (treeNodes, disabled) => {
  treeNodes.forEach((node) => {
    node.disabled = disabled
    if (node.childrens) {
      setDisabled(node.childrens, disabled)
    }
  })
}

// 当前ID和其子组织全部disabled
const findNode = (nodes, ID) => {
  nodes.forEach((node) => {
    if (node.ID === ID) {
      setDisabled([node], true)
    }
    if (node.childrens) {
      findNode(node.childrens, ID)
    }
  })
}

// 编辑组织弹窗打开
const editOrg = async(row) => {
  const res = await findOrganization({ ID: row.ID })
  if (res.code === 0) {
    findNode([treeData.value], row.ID)
    orgForm.value = {
      ID: res.data.reorg.ID,
      parentID: res.data.reorg.parentID,
      name: res.data.reorg.name,
    }
    orgType.value = 'edit'
    orgDialog.value = true
  }
}

// 删除组织
const deleteOrg = async(row) => {
  ElMessageBox.confirm('确定删除该组织吗？', '提示', {
    type: 'warning',
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    showClose: false,
  }).then(async() => {
    const res = await deleteOrganization({
      ID: row.ID,
    })
    if (res.code === 0) {
      ElMessage.success('删除成功')
      getOrganizationTreeFunc()
      getTableData()
    }
  }).catch(() => {
    ElMessage.info('取消删除')
  })
}

// 对选中组织进行编辑或添加操作
const orgEnter = async() => {
  switch (orgType.value) {
    case 'add':
    {
      const res = await createOrganization(orgForm.value)
      if (res.code === 0) {
        orgClear()
        getOrganizationTreeFunc()
      }
      break
    }
    case 'edit':
    {
      if (orgForm.value.ID === orgForm.value.parentID) {
        ElMessage.error('父组织不能和本组织相同')
        return
      }
      const res = await updateOrganization(orgForm.value)
      if (res.code === 0) {
        orgClear()
        getOrganizationTreeFunc()
      }
      break
    }
    default:
      break
  }
}




</script>

<style lang="scss">
.org-top{
  padding-bottom: 20px;
}
  .gva-user-box{
  @apply flex flex-row justify-between h-[calc(100vh-170px)] gap-2;
  &-left{
    @apply w-80 box-border p-4  dark:bg-slate-900 bg-white;
    &>.toolbar{
      @apply mb-4;
    }
     .tree-body-tree-node{
       @apply flex justify-between pr-4 flex-1;
        &-label{
          @apply flex-1;
          max-width: 100px;
          overflow:hidden;
          text-overflow:ellipsis;
          white-space:nowrap;
            }
      }
    &>.tree-body{
      height: calc(100% - 52px);
      overflow: auto;

      &::-webkit-scrollbar{
        width: 2px;
        height: 2px;
      }
    }
  }
  &-right{
    @apply w-[calc(100%-90px)] box-border p-4 dark:bg-slate-900 bg-white;
     &>.gva-search-box{
       padding-bottom: 20px;
       display: flex;
       justify-content: space-between;
       .toolbar-search{
          display: flex;
          align-items: center;
          margin-bottom: 20px;
          .el-input{
            flex: 1;
          }
          .el-button{
            margin-left: 10px;
          }
       }
    }
      &>.gva-pagination{
         margin-top: 20px;
         display: flex;
         justify-content: flex-end;
       }
    width: calc(100% - 270px);
  }
}
</style>
