import { chromium } from 'playwright'
import assert from 'node:assert/strict'
import { spawn, execFileSync } from 'node:child_process'
import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'
import net from 'node:net'

const tmp = mkdtempSync(join(tmpdir(), 'x-leave-'))
const executable = join(tmp, 'test-server')
const socket = net.createServer()
await new Promise((resolve) => socket.listen(0, '127.0.0.1', resolve))
const address = '127.0.0.1:' + socket.address().port
await new Promise((resolve) => socket.close(resolve))
execFileSync('go', ['build', '-o', executable, '.'], { cwd: '..' })
const srv = spawn(executable, ['-addr', address, '-db', join(tmp, 'smoke.db'), '-web', 'dist'], {
  stdio: 'inherit',
})
let browser
try {
  browser = await chromium.launch({ executablePath: process.env.CHROME_PATH })
  const p = await browser.newPage({ viewport: { width: 1440, height: 900 } })
  p.setDefaultTimeout(4500)
  const errors = []
  p.on('pageerror', (e) => errors.push(e.message))
  const text = (s) => p.getByText(s, { exact: true }).first()
  const button = (s) => p.getByRole('button', { name: s, exact: true }).first().click()
  const dialog = p.locator('.ant-modal')
  const input = async (i, n) => {
    const el = dialog.locator('input.ant-input-number-input').nth(i)
    await el.fill(String(n))
    await el.blur()
  }
  async function save() {
    await dialog.locator('.ant-btn-primary').click()
    await dialog.waitFor({ state: 'detached' })
  }
  const ledger = async () => await (await p.request.get('http://' + address + '/api/ledger')).json()
  await p.goto('http://' + address)
  await text('还没有假期记录').waitFor()
  await button('发放额度')
  await input(0, 5)
  await save()
  assert.equal((await ledger()).entries[0].minutes, 2175)
  await button('记录加班')
  await input(0, 10)
  await input(1, 0)
  await save()
  assert.equal((await ledger()).entries[1].minutes, 435)
  await button('登记请假')
  await dialog.locator('.ant-select').first().click()
  await p.locator('.ant-select-item-option').filter({ hasText: '调休' }).click()
  await input(0, 0)
  await input(1, 2)
  await save()
  assert.equal((await ledger()).links[0].minutes, 120)
  await p.reload()
  await text('部分使用').waitFor()
  await button('详情')
  await text('核销来源').waitFor()
  await button('撤销记录')
  await button('确认撤销')
  await text('已撤销').waitFor()
  assert.equal((await ledger()).entries[2].void, true)
  await button('记录明细')
  await p.locator('.full').waitFor()
  await p.locator('.full input[placeholder*="搜索"]').fill('已撤销')
  await wait(150)
  assert.equal(await p.locator('tbody tr').count(), 1)
  await button('工作台')
  for (const width of [320, 375, 412, 768, 830, 1024, 1280, 1920]) {
    await p.setViewportSize({ width, height: 850 })
    await wait(250)
    assert.equal(await p.evaluate(() => document.body.scrollWidth), width)
  }
  await p.setViewportSize({ width: 375, height: 812 })
  await button('登记请假')
  await input(0, 0)
  await input(1, 1)
  await input(2, 15)
  await save()
  assert.equal((await ledger()).entries[3].minutes, 75)
  await button('系统设置')
  await button('编辑')
  await input(0, 8)
  await input(1, 0)
  await save()
  assert.equal((await ledger()).employees[0].standard, 480)
  await button('新增员工')
  await p.getByPlaceholder('请输入名称').fill('周一')
  await save()
  await p.locator('.profile').click()
  await p.locator('.ant-dropdown-menu-item').filter({ hasText: '我的账户' }).click()
  await text('已撤销').waitFor()
  await p.getByTitle('切换明暗主题').click()
  await p.locator('.dark').waitFor()
  assert.deepEqual(errors, [])
  console.log('Passed desktop and mobile smoke tests')
} finally {
  await browser?.close()
  srv.kill()
  rmSync(tmp, { recursive: true, force: true })
}
