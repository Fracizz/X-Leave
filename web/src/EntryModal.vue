<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import dayjs from 'dayjs'
import { Modal, Select, Input, InputNumber, TextArea, Alert } from 'antdv-next'
import {
  actions,
  active,
  category,
  duration,
  ledger,
  person,
  standard,
  sync,
  used,
  type Action,
} from './ledger'
const props = defineProps<{ action: Action; target?: number }>()
const emit = defineEmits<{ close: []; saved: [] }>()
const busy = ref(false)
const error = ref('')
const a = props.action
const setting = a === 'settings' || a === 'employee'
const name = ref(a === 'settings' ? person.value!.name : '')
const today = dayjs().format('YYYY-MM-DD')
const date = ref(today)
const cat = ref(a === 'work' ? 2 : 1)
const note = ref('')
const days = ref(setting || a === 'work' ? 0 : 1)
const hours = ref(setting || a === 'work' ? Math.floor(standard.value / 60) : 0)
const minutes = ref(setting || a === 'work' ? standard.value % 60 : 0)
const total = computed(() => days.value * standard.value + hours.value * 60 + minutes.value)
const sources = ref<number[]>([])
const eligible = computed(() =>
  active.value
    .filter((e) => e.category === cat.value && e.kind !== 'leave' && e.date <= date.value)
    .reverse()
    .map((e) => ({ id: e.id, date: e.date, left: e.minutes - (used.value.get(e.id) || 0) }))
    .filter((r) => r.left > 0),
)
const selected = computed(() =>
  sources.value.length ? sources.value.map((id) => eligible.value.find((e) => e.id === id)!) : eligible.value,
)
const available = computed(() => selected.value.reduce((s, r) => s + r.left, 0))
const work = computed(() => active.value.filter((e) => e.kind === 'work' && e.date === date.value))
const cap = computed(() => work.value[0]?.standard ?? standard.value)
const credit = computed(() =>
  Math.min(total.value, cap.value - work.value.reduce((s, e) => s + e.minutes, 0)),
)
watch([cat, date], () => (sources.value = []), { flush: 'sync' })
const allocation = computed(() => {
  let left = total.value
  const preview = []
  for (const e of selected.value) {
    if (left <= 0) break
    const take = Math.min(left, e.left)
    preview.push(e.date + ' · #' + e.id + ' 抵扣 ' + duration(take))
    left -= take
  }
  return preview
})
async function save() {
  if (busy.value) return
  busy.value = true
  try {
    if (setting) await sync({ action: a, name: name.value, standard: total.value })
    else if (a === 'category') await sync({ action: a, name: name.value })
    else if (a === 'void') await sync({ action: a, target: props.target })
    else
      await sync({
        action: a,
        category: cat.value,
        minutes: total.value,
        date: date.value,
        note: note.value,
        sources: sources.value,
      })
    emit('saved')
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <Modal
    open
    :title="actions[a]"
    :width="480"
    :confirm-loading="busy"
    :ok-text="a === 'void' ? '确认撤销' : '保存'"
    cancel-text="取消"
    :ok-button-props="{ danger: a === 'void' }"
    @ok="save"
    @cancel="!busy && emit('close')"
  >
    <div class="form">
      <template v-if="a === 'void'">
        <div class="hint">
          确认撤销第 {{ target }} 笔记录？撤销后将更新余额并保留历史明细。撤销请假会将额度退回原来的每笔来源。
        </div>
      </template>
      <template v-else>
        <label v-if="setting || a === 'category'"
          >{{ setting ? '员工姓名' : '假期名称' }}
          <Input v-model:value="name" :maxlength="24" placeholder="请输入名称" />
        </label>
        <template v-else>
          <div class="sub">{{ person?.name }}　·　1 工作日 = {{ duration(standard) }}</div>
          <div class="row fields">
            <label
              >{{ a === 'work' ? '加班日期' : a === 'grant' ? '发放日期' : '请假日期' }}
              <input
                aria-label="日期"
                type="date"
                class="date"
                v-model="date"
                :max="a === 'leave' ? undefined : today"
              />
            </label>
            <label v-if="a !== 'work'"
              >假期类型
              <Select
                v-model:value="cat"
                :options="
                  ledger.categories
                    .filter((c) => a !== 'grant' || c.id !== 2)
                    .map((c) => ({ value: c.id, label: c.name }))
                "
              />
            </label>
          </div>
        </template>
        <template v-if="a !== 'category'">
          <div>
            {{
              setting
                ? '每日标准工时'
                : a === 'work'
                  ? '实际加班时长'
                  : a === 'leave'
                    ? '请假时长'
                    : '发放额度'
            }}
            <div class="row units">
              <template v-if="!setting && a !== 'work'"
                ><InputNumber
                  v-model:value="days"
                  aria-label="天"
                  :min="0"
                  :max="366"
                  :precision="0"
                />天</template
              >
              <InputNumber
                v-model:value="hours"
                aria-label="小时"
                :min="0"
                :max="setting || a === 'work' ? 24 : 8784"
                :precision="0"
              />小时
              <InputNumber v-model:value="minutes" aria-label="分钟" :min="0" :max="59" :precision="0" />分钟
            </div>
          </div>
          <template v-if="a === 'leave'">
            <label
              >核销来源
              <Select
                mode="multiple"
                allow-clear
                v-model:value="sources"
                placeholder="自动按最早可用额度核销"
                :options="
                  eligible.map((r) => ({
                    value: r.id,
                    label: r.date + ' · #' + r.id + ' 剩余 ' + duration(r.left),
                  }))
                "
              />
            </label>
            <div class="hint">
              可用{{ category(cat) }} {{ duration(available) }}，本次扣除 <b>{{ duration(total) }}</b>
              <div v-if="total > available" class="warn">
                额度不足，还差 {{ duration(total - available) }}
              </div>
              <div v-else v-for="line in allocation" :key="line">{{ line }}</div>
              <div v-if="date > today">未来的请假会立即占用额度。</div>
            </div>
          </template>
          <div v-else-if="a === 'work'" class="hint">
            获得调休 <b>{{ duration(credit) }}</b
            >，当天最多 {{ duration(cap) }}。
            <div v-if="total > credit">超出 {{ duration(total - credit) }}，仅保留实际加班记录。</div>
          </div>
          <div v-else-if="setting" class="hint">
            每天最多获得 1 天调休。历史记录保留原始分钟数，余额按当前标准折算。
          </div>
          <div v-else class="hint">
            本次发放{{ category(cat) }} <b>{{ duration(total) }}</b>
          </div>
          <label v-if="!setting"
            >备注<TextArea
              v-model:value="note"
              placeholder="选填，可记录审批编号或事由"
              :maxlength="200"
              :rows="2"
          /></label>
        </template>
      </template>
      <Alert v-if="error" type="error" :title="error" show-icon />
    </div>
  </Modal>
</template>
