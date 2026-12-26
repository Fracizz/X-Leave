<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import dayjs from 'dayjs'
import { Input, Select, Pagination, Segmented } from 'antdv-next'
import { Timer, CalendarMinus, Gift, ChevronRight, Search, ClipboardList } from 'lucide-vue-next'
import { rows, ledger, kinds, status, category, duration, type Entry } from './ledger'
const props = defineProps<{ all: boolean; initialDate?: string; initialCategory?: number }>()
defineEmits<{ details: [row: Entry]; more: [kind: string] }>()
const kind = defineModel<string>('kind', { required: true })
const search = ref('')
const date = ref(props.initialDate)
const cat = ref(props.initialCategory)
const page = ref(1)
function resetFilters() {
  date.value = ''
  cat.value = undefined
  search.value = ''
  kind.value = ''
}
const options = [
  { label: '全部', value: '' },
  { label: '加班', value: 'work' },
  { label: '请假', value: 'leave' },
  { label: '发放', value: 'grant' },
]
const filtered = computed(() =>
  rows.value.filter(
    (e) =>
      (!kind.value || e.kind === kind.value) &&
      (!date.value || e.date === date.value) &&
      (!cat.value || e.category === cat.value) &&
      (!search.value ||
        [e.note, e.date, status(e), category(e.category), kinds[e.kind]]
          .join(' ')
          .includes(search.value.trim())),
  ),
)
watch(filtered, () => (page.value = 1))
const visible = computed(() =>
  props.all ? filtered.value.slice((page.value - 1) * 12, page.value * 12) : filtered.value.slice(0, 7),
)
</script>
<template>
  <section class="panel records" :class="{ full: all }">
    <div class="row record-head">
      <h2 v-if="!all">最近记录</h2>
      <Segmented v-model:value="kind" :options="options" />
      <button v-if="!all" class="link row" @click="$emit('more', kind)">
        查看全部<ChevronRight :size="15" />
      </button>
      <template v-else>
        <Select
          v-model:value="cat"
          allow-clear
          placeholder="全部假期"
          :options="ledger.categories.map((c) => ({ value: c.id, label: c.name }))"
          style="width: 135px"
        />
        <input type="date" class="date" v-model="date" aria-label="记录日期" />
        <Input v-model:value="search" placeholder="搜索备注、状态" allow-clear style="width: 180px"
          ><template #prefix><Search :size="15" /></template
        ></Input>
        <button class="link" @click="resetFilters">重置</button>
      </template>
    </div>
    <table v-if="visible.length">
      <thead>
        <tr>
          <th>日期</th>
          <th>业务类型</th>
          <th>假期类型</th>
          <th>额度变动</th>
          <th v-if="all" class="note">备注</th>
          <th>状态</th>
          <th>操作</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="e in visible" :key="e.id" :class="{ void: e.void }" @click="$emit('details', e)">
          <td>
            <span class="long-date">{{ e.date }}</span
            ><span class="short-date">{{ dayjs(e.date).format('MM-DD') }}</span>
          </td>
          <td>
            <span class="row"
              ><i class="kind" :class="e.kind"
                ><component :is="{ work: Timer, leave: CalendarMinus, grant: Gift }[e.kind]" :size="16" /></i
              >{{ kinds[e.kind] }}</span
            >
          </td>
          <td>{{ category(e.category) }}</td>
          <td :class="e.kind === 'leave' ? 'minus' : 'plus'">
            {{ e.minutes ? (e.kind === 'leave' ? '−' : '+') : '' }}{{ duration(e.minutes, e.standard) }}
          </td>
          <td v-if="all" class="note" :title="e.note">{{ e.note || '—' }}</td>
          <td>
            <span
              class="status"
              :class="{
                done: e.kind === 'leave' || status(e) === '已用完',
                partial: status(e) === '部分使用',
              }"
              >{{ status(e) }}</span
            >
          </td>
          <td><button class="link">详情</button></td>
        </tr>
      </tbody>
    </table>
    <div v-else class="empty">
      <ClipboardList :size="44" stroke-width="1.4" />
      <b>{{ rows.length ? '没有符合条件的记录' : '还没有假期记录' }}</b>
      <p>{{ rows.length ? '切换筛选条件后再试' : '发放假期额度或记录加班后，就可以在这里查看明细。' }}</p>
    </div>
    <div class="pager" v-if="all && filtered.length">
      <Pagination
        v-model:current="page"
        :total="filtered.length"
        :page-size="12"
        :show-size-changer="false"
        :show-total="(n: number) => '共 ' + n + ' 条'"
      />
    </div>
  </section>
</template>
