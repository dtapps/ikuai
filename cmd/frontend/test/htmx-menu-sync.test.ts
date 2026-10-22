// @vitest-environment happy-dom
import { beforeEach, describe, expect, it, vi } from 'vitest'

type MenuSyncExtension = {
  init: (internalAPI: unknown) => void
  htmx_after_request: (elt: unknown, detail: unknown) => void
}

// 注意：vitest 会在测试体执行前清空 mock 的调用记录
// （实测模块加载时 calls=1，进入测试后 calls=0），
// 所以注册信息必须落到普通变量，不能依赖 mock.calls 或 toHaveBeenCalledWith。
let registeredName = ''
let menuSyncExt: MenuSyncExtension

// htmx-menu-sync.js 是 IIFE，import 时立即调用 htmx.registerExtension。
// 静态 import 会被提升到桩代码之前执行，导致 htmx is not defined，
// 因此必须先用 vi.stubGlobal 打桩，再动态 import。
const registerExtension = vi.fn((name: string, ext: MenuSyncExtension) => {
  registeredName = name
  menuSyncExt = ext
})
vi.stubGlobal('htmx', { registerExtension })

await import('../../backend/static/js/htmx-menu-sync.js')

function makeResponse(headers: Record<string, string>, status = 200) {
  return { status, headers: new Headers(headers) } as unknown as Response
}

/** 构造侧边栏菜单项 */
function menuLink(menuId: string | null, active = false): HTMLElement {
  const a = document.createElement('a')
  if (menuId !== null) {
    a.setAttribute('data-menu', menuId)
  }
  if (active) {
    a.classList.add('active')
  }
  return a
}

function buildSidebar(...links: HTMLElement[]) {
  const sidebar = document.createElement('div')
  sidebar.id = 'sidebar'
  sidebar.append(...links)
  document.body.append(sidebar)
}

beforeEach(() => {
  document.body.innerHTML = ''
})

describe('menu-sync 扩展注册', () => {
  it('以 menu-sync 名称注册，并提供钩子', () => {
    expect(registeredName).toBe('menu-sync')

    expect(typeof menuSyncExt.init).toBe('function')
    expect(typeof menuSyncExt.htmx_after_request).toBe('function')
    expect(() => menuSyncExt.init({})).not.toThrow()
  })
})

describe('htmx_after_request（菜单同步）', () => {
  it('HX-Trigger 含 updateMenu 时，匹配项加 active、其余移除', () => {
    const target = menuLink('dashboard')
    const other = menuLink('logs', true)
    buildSidebar(target, other)

    menuSyncExt.htmx_after_request(null, {
      ctx: { response: makeResponse({ 'HX-Trigger': JSON.stringify({ updateMenu: 'dashboard' }) }) },
    })

    expect(target.classList.contains('active')).toBe(true)
    expect(other.classList.contains('active')).toBe(false)
  })

  it('小写的 hx-trigger 同样被识别', () => {
    const target = menuLink('dashboard')
    buildSidebar(target)

    menuSyncExt.htmx_after_request(null, {
      ctx: { response: makeResponse({ 'hx-trigger': JSON.stringify({ updateMenu: 'dashboard' }) }) },
    })

    expect(target.classList.contains('active')).toBe(true)
  })

  it('没有 data-menu 的链接被跳过', () => {
    const plain = menuLink(null)
    buildSidebar(plain)

    menuSyncExt.htmx_after_request(null, {
      ctx: { response: makeResponse({ 'HX-Trigger': JSON.stringify({ updateMenu: 'dashboard' }) }) },
    })

    expect(plain.classList.contains('active')).toBe(false)
  })

  it('没有 HX-Trigger 头时提前返回，DOM 不变', () => {
    const link = menuLink('dashboard')
    buildSidebar(link)

    menuSyncExt.htmx_after_request(null, { ctx: { response: makeResponse({}) } })

    expect(link.classList.contains('active')).toBe(false)
  })

  it('detail.ctx.response 缺失时静默返回', () => {
    expect(() => menuSyncExt.htmx_after_request(null, { ctx: {} })).not.toThrow()
    expect(() => menuSyncExt.htmx_after_request(null, {})).not.toThrow()
  })

  it('trigger 是非 JSON 纯字符串时被 catch 吞掉，不抛错', () => {
    const link = menuLink('dashboard')
    buildSidebar(link)

    expect(() =>
      menuSyncExt.htmx_after_request(null, {
        ctx: { response: makeResponse({ 'HX-Trigger': 'plainStringTrigger' }) },
      }),
    ).not.toThrow()
    expect(link.classList.contains('active')).toBe(false)
  })

  it('trigger 是 JSON 但不含 updateMenu 时不做任何改动', () => {
    const link = menuLink('dashboard', true)
    buildSidebar(link)

    menuSyncExt.htmx_after_request(null, {
      ctx: { response: makeResponse({ 'HX-Trigger': JSON.stringify({ somethingElse: 1 }) }) },
    })

    // 无 updateMenu 时不进入同步逻辑，active 保持原状
    expect(link.classList.contains('active')).toBe(true)
  })
})
