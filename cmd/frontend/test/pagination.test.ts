// @vitest-environment happy-dom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import '../../backend/static/js/components/pagination.js'

type PaginationModule = {
  changePage: (page: number, size: number) => void
}

const pagination = (window as unknown as { components: { pagination: PaginationModule } }).components
  .pagination

const ORIGIN = 'https://ikuai.test'

// changePage 末尾会执行 location.href = ... 触发真实跳转。
// 用带 get/set 访问器的普通对象替换 location：既阻断导航，又能捕获最终赋值。
let currentHref: string
let assignedHref: string | undefined

function stubLocation(initialHref: string) {
  currentHref = initialHref
  assignedHref = undefined
  vi.stubGlobal('location', {
    origin: ORIGIN,
    get href() {
      return currentHref
    },
    set href(v: string) {
      assignedHref = v
    },
  } as unknown as Location)
}

beforeEach(() => {
  localStorage.clear()
  stubLocation(`${ORIGIN}/monitor/load?page=3&page_size=10`)
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('changePage', () => {
  it('把分页大小写入 localStorage', () => {
    pagination.changePage(2, 50)

    expect(localStorage.getItem('pref_page_size')).toBe('50')
  })

  it('写入 30 天有效的全局 Cookie 供 Go 后端读取', () => {
    // document.cookie 的 getter 按规范只回 name=value，不回 path/max-age 等属性，
    // 因此 spy setter 拿到原始字符串来校验属性。
    const cookieSet = vi.spyOn(document, 'cookie', 'set')

    pagination.changePage(2, 50)

    expect(cookieSet).toHaveBeenCalledTimes(1)
    const raw = cookieSet.mock.calls[0][0] as string
    expect(raw).toContain('pref_page_size=50')
    expect(raw).toContain('path=/')
    expect(raw).toContain('max-age=2592000')

    cookieSet.mockRestore()
  })

  it('Cookie 值可被正常读回', () => {
    pagination.changePage(2, 50)

    expect(document.cookie).toContain('pref_page_size=50')
  })

  it('在保留既有查询参数的前提下覆盖 page 与 page_size', () => {
    pagination.changePage(7, 25)

    expect(assignedHref).toBe(`${ORIGIN}/monitor/load?page=7&page_size=25`)
  })

  it('URL 原本没有分页参数时也能正确补上', () => {
    stubLocation(`${ORIGIN}/monitor/devices`)

    pagination.changePage(1, 20)

    expect(assignedHref).toBe(`${ORIGIN}/monitor/devices?page=1&page_size=20`)
  })
})

describe('模块挂载幂等', () => {
  it('已存在 components.pagination 时不覆盖既有实现', async () => {
    vi.resetModules()
    const existing = { changePage: vi.fn() }
    ;(window as unknown as { components: { pagination: unknown } }).components = {
      pagination: existing,
    }

    await import('../../backend/static/js/components/pagination.js')

    expect(
      (window as unknown as { components: { pagination: unknown } }).components
        .pagination,
    ).toBe(existing)
  })
})
