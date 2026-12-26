<script setup lang="ts">
import { computed } from 'vue'
import { Modal, Button } from 'antdv-next'
import { ledger, kinds, used, status, category, duration, byID, type Entry } from './ledger'
const props = defineProps<{ e: Entry }>()
defineEmits<{ close: []; void: []; open: [row: Entry] }>()
const links = computed(() =>
  ledger.value.links
    .filter((l) => l.source === props.e.id || l.request === props.e.id)
    .map((l) => ({
      row: byID.value.get(l.source === props.e.id ? l.request : l.source)!,
      minutes: l.minutes,
    })),
)
</script>
<template>
  <Modal open title="记录详情" :width="480" @cancel="$emit('close')">
    <dl>
      <dt>记录编号</dt>
      <dd>#{{ e.id }} · {{ e.date }}</dd>
      <dt>业务类型</dt>
      <dd>{{ kinds[e.kind] }} · {{ category(e.category) }} · {{ status(e) }}</dd>
      <template v-if="e.kind === 'work'"
        ><dt>实际加班</dt>
        <dd>{{ duration(e.actual) }}{{ e.actual > e.minutes ? '（已按当日上限折算）' : '' }}</dd></template
      >
      <dt>额度变动</dt>
      <dd>{{ e.kind === 'leave' ? '−' : '+' }}{{ duration(e.minutes) }}{{ e.void ? '（已撤销）' : '' }}</dd>
      <template v-if="e.kind !== 'leave' && !e.void"
        ><dt>剩余额度</dt>
        <dd>{{ duration(e.minutes - (used.get(e.id) || 0)) }}</dd></template
      >
      <dt>当时日工时</dt>
      <dd>{{ duration(e.standard) }}</dd>
      <dt>备注</dt>
      <dd>{{ e.note || '—' }}</dd>
    </dl>
    <div class="hint">
      <b>{{ e.kind === 'leave' ? '核销来源' : '关联请假' }}</b>
      <div v-if="!links.length">暂无关联记录</div>
      <button class="link row" v-for="l in links" :key="l.row.id" @click="$emit('open', l.row)">
        #{{ l.row.id }} · {{ l.row.date }} · {{ duration(l.minutes) }}
        {{ l.row.void || e.void ? '（已撤销）' : '' }}
      </button>
    </div>
    <template #footer>
      <Button v-if="!e.void" danger @click="$emit('void')">撤销记录</Button>
      <Button type="primary" @click="$emit('close')">关闭</Button>
    </template>
  </Modal>
</template>
