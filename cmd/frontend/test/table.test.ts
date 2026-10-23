// @vitest-environment happy-dom
import { beforeEach, describe, expect, it, vi } from 'vitest'

// 被测源码是浏览器全局脚本：执行后挂到 window.fragments.table。
// 静态 import 会先于测试体执行，正好完成挂载。
import '../../backend/static/js/fragments/table.js'

type TableModule = {
  syncAccountButtons: (currentID: string | number, themeKey: string) => void
  syncTabButtons: (activeTab: string, themeKey: string) => void
}

const table = (window as unknown as { fragments: { table: TableModule } }).fragments.table

/** 构造一个账号按钮，hx-get 携带 account_id */
function accountBtn(accountId: string | null, extraClass = ''): HTMLElement {
  const btn = document.createElement('button')
  btn.className = `account-btn ${extraClass}`.trim()
  if (accountId !== null) {
    btn.setAttribute('hx-get', `/?account_id=${accountId}`)
  }
  return btn
}

/** 构造一个 Tab 按钮，hx-get 携带 tab */
function tabBtn(tab: string | null, extraClass = ''): HTMLElement {
  const btn = document.createElement('button')
  btn.className = `tab-btn ${extraClass}`.trim()
  if (tab !== null) {
    btn.setAttribute('hx-get', `/?tab=${tab}`)
  }
  return btn
}

beforeEach(() => {
  document.body.innerHTML = ''
})

describe('syncAccountButtons', () => {
  it('命中 id=0（全部聚合）时使用拼接出的主题色类，并清掉其他激活类', () => {
    const target = accountBtn('0', 'account-btn-active account-btn-sky')
    document.body.append(target, accountBtn('7'))

    table.syncAccountButtons(0, 'emerald')

    expect(target.classList.contains('account-btn-emerald')).toBe(true)
    // 通用高亮类与其他主题类必须被移除
    expect(target.classList.contains('account-btn-active')).toBe(false)
    expect(target.classList.contains('account-btn-sky')).toBe(false)
  })

  it('命中普通账号时使用通用高亮类，而非主题色类', () => {
    const target = accountBtn('7')
    document.body.append(target)

    table.syncAccountButtons(7, 'emerald')

    expect(target.classList.contains('account-btn-active')).toBe(true)
    expect(target.classList.contains('account-btn-emerald')).toBe(false)
  })

  it('未命中的按钮不添加任何激活类', () => {
    const other = accountBtn('7')
    document.body.append(other)

    table.syncAccountButtons(99, 'emerald')

    expect(other.classList.contains('account-btn-active')).toBe(false)
    expect(other.classList.contains('account-btn-emerald')).toBe(false)
  })

  it('字符串 "0" 与数字 0 等价（都走聚合分支）', () => {
    const byString = accountBtn('0')
    const byNumber = accountBtn('0')
    document.body.append(byString, byNumber)

    table.syncAccountButtons('0', 'sky')
    table.syncAccountButtons(0, 'sky')

    expect(byString.classList.contains('account-btn-sky')).toBe(true)
    expect(byNumber.classList.contains('account-btn-sky')).toBe(true)
  })

  it('没有 hx-get 的按钮被安全跳过，不抛错', () => {
    const noAttr = accountBtn(null)
    document.body.append(noAttr)

    expect(() => table.syncAccountButtons(1, 'emerald')).not.toThrow()
    expect(noAttr.classList.contains('account-btn-active')).toBe(false)
  })

  it('hx-get 非法 URL 时走 catch 分支，不影响其他按钮', () => {
    const broken = document.createElement('button')
    broken.className = 'account-btn'
    broken.setAttribute('hx-get', 'http://[invalid-url')
    const good = accountBtn('1')
    document.body.append(broken, good)

    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})

    expect(() => table.syncAccountButtons(1, 'emerald')).not.toThrow()
    expect(good.classList.contains('account-btn-active')).toBe(true)

    errorSpy.mockRestore()
  })
})

describe('syncTabButtons', () => {
  it('命中的 tab 按钮添加主题类', () => {
    const active = tabBtn('logs')
    document.body.append(active, tabBtn('settings'))

    table.syncTabButtons('logs', 'sky')

    expect(active.classList.contains('tab-btn-sky')).toBe(true)
  })

  it('切换主题时会移除上一个主题的类', () => {
    const btn = tabBtn('logs', 'tab-btn-emerald')
    document.body.append(btn)

    table.syncTabButtons('logs', 'sky')

    expect(btn.classList.contains('tab-btn-emerald')).toBe(false)
    expect(btn.classList.contains('tab-btn-sky')).toBe(true)
  })

  it('未命中的 tab 按钮不添加类', () => {
    const btn = tabBtn('settings')
    document.body.append(btn)

    table.syncTabButtons('logs', 'sky')

    expect(btn.classList.contains('tab-btn-sky')).toBe(false)
  })

  it('没有 hx-get 的按钮被安全跳过', () => {
    const noAttr = tabBtn(null)
    document.body.append(noAttr)

    expect(() => table.syncTabButtons('logs', 'sky')).not.toThrow()
    expect(noAttr.classList.contains('tab-btn-sky')).toBe(false)
  })

  it('hx-get 非法 URL 时走 catch 分支且不抛错', () => {
    const broken = document.createElement('button')
    broken.className = 'tab-btn'
    broken.setAttribute('hx-get', 'http://[invalid-url')
    document.body.append(broken)

    const errorSpy = vi.spyOn(console, 'error').mockImplementation(() => {})

    expect(() => table.syncTabButtons('logs', 'sky')).not.toThrow()

    errorSpy.mockRestore()
  })
})

describe('模块挂载幂等', () => {
  it('已存在 fragments.table 时不覆盖既有实现', async () => {
    vi.resetModules()
    const existing = { syncAccountButtons: vi.fn(), syncTabButtons: vi.fn() }
    ;(window as unknown as { fragments: { table: unknown } }).fragments = {
      table: existing,
    }

    await import('../../backend/static/js/fragments/table.js')

    expect(
      (window as unknown as { fragments: { table: unknown } }).fragments.table,
    ).toBe(existing)
  })
})
