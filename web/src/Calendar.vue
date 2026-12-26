<script setup lang="ts">
import dayjs from 'dayjs'
import { ref, computed } from 'vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { active, kinds, duration, standard } from './ledger'
const month = ref(dayjs().startOf('month'))
const emit = defineEmits<{ select: [date: string] }>()
const entries = computed(() => active.value.filter((e) => e.date.startsWith(month.value.format('YYYY-MM'))))
const days = computed(() => {
  const offset = (month.value.day() + 6) % 7
  return Array.from({ length: Math.ceil((offset + month.value.daysInMonth()) / 7) * 7 }, (_, i) => {
    const date = month.value.add(i - offset, 'day')
    const key = date.format('YYYY-MM-DD')
    const dots = [...new Set(entries.value.filter((e) => e.date === key).map((e) => e.kind))]
    return {
      key,
      num: date.date(),
      outside: date.month() !== month.value.month(),
      today: date.isSame(dayjs(), 'day'),
      dots,
    }
  })
})
const summary = computed(() =>
  ['work', 'leave'].map((kind) => ({
    label: kind === 'work' ? '加班转调休' : '请假合计',
    total: entries.value.filter((e) => e.kind === kind).reduce((s, e) => s + e.minutes, 0),
  })),
)
</script>
<template>
  <section class="calendar panel">
    <div class="row split">
      <h2>假期日历</h2>
      <button class="today-link" @click="month = dayjs().startOf('month')">今天</button>
    </div>
    <div class="row split month">
      <button class="icon" aria-label="上个月" @click="month = month.subtract(1, 'month')">
        <ChevronLeft />
      </button>
      <b>{{ month.format('YYYY 年 M 月') }}</b>
      <button class="icon" aria-label="下个月" @click="month = month.add(1, 'month')">
        <ChevronRight />
      </button>
    </div>
    <div class="week">
      <span v-for="w in '一二三四五六日'" :key="w">{{ w }}</span>
    </div>
    <div class="days">
      <button
        v-for="d in days"
        :key="d.key"
        :class="{ outside: d.outside, today: d.today }"
        :title="'查看 ' + d.key + ' 记录'"
        @click="emit('select', d.key)"
      >
        <span>{{ d.num }}</span>
        <i><em v-for="k in d.dots" :key="k" :class="k" /></i>
      </button>
    </div>
    <div class="legend row">
      <span v-for="k in ['work', 'leave', 'grant'] as const" :key="k"><em :class="k" />{{ kinds[k] }}</span>
    </div>
    <div class="summary row">
      <div v-for="s in summary" :key="s.label">
        <div class="sub">{{ s.label }}</div>
        <b>{{ duration(s.total, standard) }}</b>
      </div>
    </div>
  </section>
</template>
