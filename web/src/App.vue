<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import dayjs from 'dayjs'
import { Button, ConfigProvider, Dropdown, Alert, theme } from 'antdv-next'
import zhCN from 'antdv-next/locale/zh_CN'
import {
  LayoutDashboard,
  ListOrdered,
  Settings,
  Sun,
  Moon,
  RefreshCw,
  ChevronDown,
  CalendarDays,
  Gift,
  Timer,
  Plus,
  Download,
  Clock3,
} from 'lucide-vue-next'
import { standardDesignTokens, standardDesignComponents, CLASSIC_PRIMARY_COLOR } from './design-system'
import {
  ledger,
  sync,
  employee,
  person,
  selectEmployee,
  standard,
  duration,
  actions,
  type Action,
  type Entry,
} from './ledger'
import Balances from './Balances.vue'
import Calendar from './Calendar.vue'
import Records from './Records.vue'
import EntryModal from './EntryModal.vue'
import Details from './Details.vue'

const pages = ['工作台', '记录明细', '系统设置']
const page = ref(0)
const kind = ref('')
const date = ref('')
const cat = ref<number>()
const dark = ref(localStorage.getItem('theme') === 'dark')
const action = ref<Action>()
const detail = ref<Entry>()
const error = ref('')
const notice = ref('')
const loading = ref(false)
const menu = computed(() => [
  ...ledger.value.employees.map((e) => ({ key: String(e.id), label: e.name })),
  { key: 'add', label: '＋ 新增员工' },
])
function navigate(i: number, k = '', d = '', c?: number) {
  page.value = i
  kind.value = k
  date.value = d
  cat.value = c
}
function toggle() {
  dark.value = !dark.value
  localStorage.setItem('theme', dark.value ? 'dark' : 'light')
}
function choose(key: string) {
  if (key === 'add') {
    action.value = 'employee'
    return
  }
  selectEmployee(Number(key))
  navigate(0)
}
let timer: number
function toast(text: string) {
  notice.value = text
  clearTimeout(timer)
  timer = window.setTimeout(() => (notice.value = ''), 2200)
}
async function refresh(manual = false) {
  loading.value = true
  try {
    await sync()
    error.value = ''
    if (manual) toast('已刷新账本')
  } catch {
    error.value = '无法读取账本，请检查服务并刷新重试。'
  } finally {
    loading.value = false
  }
}
function saved() {
  toast(action.value === 'void' ? '记录已撤销' : '保存成功')
  if (action.value === 'employee') navigate(0)
  action.value = undefined
  detail.value = undefined
}
onMounted(() => refresh())
</script>
<template>
  <ConfigProvider
    :locale="zhCN"
    :theme="{
      algorithm: dark ? theme.darkAlgorithm : theme.defaultAlgorithm,
      token: { ...standardDesignTokens, colorPrimary: CLASSIC_PRIMARY_COLOR },
      components: standardDesignComponents,
    }"
  >
    <div class="shell" :class="{ dark }">
      <header>
        <div class="wrap row">
          <button class="logo row" @click="navigate(0)">
            <img width="33" height="33" src="/mark.svg" alt="" />X-Leave
          </button>
          <nav class="row">
            <button
              class="row"
              v-for="(label, i) in pages"
              :key="label"
              :class="{ current: i === page }"
              @click="navigate(i)"
            >
              <component :is="[LayoutDashboard, ListOrdered, Settings][i]" :size="17" />{{ label }}
            </button>
          </nav>
          <div class="tools row">
            <button class="icon" title="刷新账本" :disabled="loading" @click="refresh(true)">
              <RefreshCw :size="17" :class="{ spin: loading }" />
            </button>
            <button class="icon" title="切换明暗主题" @click="toggle">
              <component :is="dark ? Sun : Moon" :size="18" />
            </button>
            <span class="divider" />
            <Dropdown
              :trigger="['click']"
              placement="bottomRight"
              :menu="{ items: menu, selectedKeys: [String(employee)], onClick: (e) => choose(String(e.key)) }"
            >
              <button class="profile row">
                <i>{{ person?.name[0] }}</i
                ><span>{{ person?.name }}</span
                ><ChevronDown :size="14" />
              </button>
            </Dropdown>
          </div>
        </div>
      </header>
      <div v-if="notice" class="toast" role="status">{{ notice }}</div>
      <main class="wrap">
        <Alert v-if="error" type="error" :title="error" show-icon />
        <template v-if="person">
          <div class="heading row split">
            <div class="row title">
              <h1>{{ page === 0 ? '假期概览' : pages[page] }}</h1>
              <span class="row sub" v-if="page === 0"
                ><CalendarDays :size="16" />{{ dayjs().format('YYYY年M月D日 dddd') }}</span
              >
            </div>
            <div v-if="page !== 2" class="row buttons">
              <Button
                v-for="a in ['grant', 'work', 'leave'] as const"
                :key="a"
                :type="a === 'leave' ? 'primary' : 'default'"
                @click="action = a"
              >
                <template #icon
                  ><component :is="{ grant: Gift, work: Timer, leave: Plus }[a]" :size="16" /></template
                >{{ actions[a] }}
              </Button>
            </div>
          </div>
          <Balances v-if="page === 0" @select="navigate(1, '', '', $event)" />
          <div v-if="page !== 2" :class="{ columns: page === 0 }">
            <Records
              :key="[page, employee, date, cat].join('/')"
              v-model:kind="kind"
              :all="page === 1"
              :initial-date="date"
              :initial-category="cat"
              @details="detail = $event"
              @more="navigate(1, $event)"
            />
            <Calendar v-if="page === 0" @select="navigate(1, '', $event)" />
          </div>
          <section v-else class="settings">
            <div class="panel">
              <div class="row split">
                <h2>员工账户</h2>
                <Button @click="action = 'employee'">新增员工</Button>
              </div>
              <p>当前账本由一人管理，可切换员工分别记账。同一服务的访问者共享全部数据。</p>
              <div class="item row split" v-for="p in ledger.employees" :key="p.id">
                <b>{{ p.name }}</b
                ><span>{{ duration(p.standard) }} / 天</span>
                <button
                  class="link"
                  @click="p.id === employee ? (action = 'settings') : selectEmployee(p.id)"
                >
                  {{ p.id === employee ? '编辑' : '切换' }}
                </button>
              </div>
            </div>
            <div class="panel">
              <div class="row split">
                <h2>假期类型</h2>
                <Button @click="action = 'category'">新增类型</Button>
              </div>
              <p>所有员工共用假期类型，额度单独计算。</p>
              <div class="item row split" v-for="c in ledger.categories" :key="c.id">
                <b>{{ c.name }}</b
                >{{ c.id === 2 ? '加班自动转入，每日最多 1 天' : '手动发放' }}
              </div>
            </div>
            <div class="panel">
              <h2>账本备份</h2>
              <p>下载包含全部员工、假期额度和核销流水的 SQLite 数据库。恢复步骤见 README。</p>
              <a class="row link" href="/api/backup" download><Download :size="16" />下载备份</a>
            </div>
          </section>
          <footer class="row">
            <Clock3 :size="14" />1 工作日 = {{ duration(standard) }}<span>·</span>每日加班最多转入 1 天调休
          </footer>
        </template>
      </main>
      <Details
        v-if="detail && !action"
        :e="detail"
        @close="detail = undefined"
        @open="detail = $event"
        @void="action = 'void'"
      />
      <EntryModal
        v-if="action"
        :action="action"
        :target="detail?.id"
        @saved="saved"
        @close="action = undefined"
      />
    </div>
  </ConfigProvider>
</template>
