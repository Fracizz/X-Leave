import { computed, ref } from 'vue'

export type Kind = 'grant' | 'work' | 'leave'
export type Action = Kind | 'settings' | 'employee' | 'category' | 'void'
export type Entry = {
  id: number
  employee: number
  category: number
  kind: Kind
  date: string
  actual: number
  minutes: number
  standard: number
  void: boolean
  note: string
}
type Ledger = {
  revision: number
  employees: { id: number; name: string; standard: number }[]
  categories: { id: number; name: string }[]
  entries: Entry[]
  links: { request: number; source: number; minutes: number }[]
}
export const kinds = { grant: '额度发放', work: '加班', leave: '请假' }
export const actions = {
  grant: '发放额度',
  work: '记录加班',
  leave: '登记请假',
  settings: '编辑账户',
  employee: '新增员工',
  category: '新增假期类型',
  void: '撤销记录',
}
export const ledger = ref<Ledger>({ revision: 0, employees: [], categories: [], entries: [], links: [] })
export const employee = ref(Number(localStorage.getItem('employee')) || 1)
export const person = computed(() => ledger.value.employees.find((e) => e.id === employee.value))
export const standard = computed(() => person.value?.standard ?? 435)
export const rows = computed(() =>
  ledger.value.entries.filter((e) => e.employee === employee.value).reverse(),
)
export const active = computed(() => rows.value.filter((e) => !e.void))
export const byID = computed(() => new Map(rows.value.map((e) => [e.id, e])))
export const used = computed(() => {
  const totals = new Map<number, number>()
  for (const a of ledger.value.links) {
    if (byID.value.get(a.request)?.void === false)
      totals.set(a.source, (totals.get(a.source) ?? 0) + a.minutes)
  }
  return totals
})
export const accounts = computed(() =>
  ledger.value.categories.map((c) => {
    let total = 0,
      spent = 0
    for (const e of active.value)
      if (e.category === c.id) {
        if (e.kind === 'leave') spent += e.minutes
        else total += e.minutes
      }
    return { ...c, total, spent, balance: total - spent }
  }),
)
export function category(id: number) {
  return ledger.value.categories.find((c) => c.id === id)?.name
}
export function duration(minutes: number, day = 0) {
  const days = day ? Math.floor(minutes / day) : 0
  const rest = day ? minutes % day : minutes
  const hours = Math.floor(rest / 60)
  if (!minutes && day) return '0 天'
  return (
    [days && days + ' 天', hours && hours + ' 小时', rest % 60 && (rest % 60) + ' 分钟']
      .filter(Boolean)
      .join(' ') || '0 小时'
  )
}
export function status(e: Entry) {
  if (e.void) return '已撤销'
  if (e.kind === 'leave') return '已核销'
  if (!e.minutes) return '已封顶'
  const n = used.value.get(e.id) ?? 0
  return n === e.minutes ? '已用完' : n ? '部分使用' : '未使用'
}
export function selectEmployee(id: number) {
  employee.value = id
  localStorage.setItem('employee', String(id))
}
export async function sync(command?: { action: Action; [key: string]: unknown }) {
  const res = await fetch(
    '/api/ledger',
    command
      ? {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ employee: employee.value, revision: ledger.value.revision, ...command }),
        }
      : {},
  )
  if (!res.ok) throw Error((await res.text()).trim())
  const next: Ledger = await res.json()
  ledger.value = next
  if (command?.action === 'employee') selectEmployee(next.employees.at(-1)!.id)
  else if (!person.value) selectEmployee(next.employees[0].id)
}
