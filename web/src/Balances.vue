<script setup lang="ts">
import { Palmtree, Timer, Baby, CalendarDays } from 'lucide-vue-next'
import { accounts, duration, standard } from './ledger'
import Scenery from './Scenery.vue'
defineEmits<{ select: [id: number] }>()
</script>
<template>
  <section class="accounts">
    <button
      v-for="a in accounts"
      :key="a.id"
      class="balance panel"
      :class="'cat' + a.id"
      @click="$emit('select', a.id)"
      :title="'查看' + a.name + '明细'"
    >
      <Scenery :id="a.id" />
      <div class="row card-title">
        <span class="tile"
          ><component :is="[CalendarDays, Palmtree, Timer, Baby][a.id] || CalendarDays" :size="19"
        /></span>
        <b>{{ a.name }}</b
        ><span class="sub">可用</span>
      </div>
      <div class="amount">
        <template v-if="a.balance >= standard || !a.balance"
          ><strong>{{ Math.floor(a.balance / standard) }}</strong> 天</template
        >
        <template v-if="a.balance % standard >= 60"
          ><strong>{{ Math.floor((a.balance % standard) / 60) }}</strong> 小时</template
        >
        <template v-if="(a.balance % standard) % 60"
          ><strong>{{ (a.balance % standard) % 60 }}</strong> 分</template
        >
      </div>
      <div class="bar"><i :style="{ width: (a.total ? (a.balance / a.total) * 100 : 0) + '%' }" /></div>
      <div class="row split sub">
        <span>已用 {{ duration(a.spent, standard) }}</span
        ><span>总计 {{ duration(a.total, standard) }}</span>
      </div>
    </button>
  </section>
</template>
