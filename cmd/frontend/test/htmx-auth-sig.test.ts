// @vitest-environment happy-dom
import { beforeEach, describe, expect, it, vi } from 'vitest'

// htmx-auth-sig.js 是 IIFE，import 时立即调用 htmx.registerExtension。
// 静态 import 会被提升到桩代码之前执行，导致 htmx is not defined，
// 因此必须先用 vi.stubGlobal 打桩，再动态 import。

type AuthSigExtension = {
  init: (internalAPI: unknown) => void
  htmx_config_request: (elt: unknown, detail: unknown) => void
  htmx_after_request: (elt: unknown, detail: unknown) => void
}

// 注意：vitest 会在测试体执行前清空 mock 的调用记录
// （实测模块加载时 calls=1，进入测试后 calls=0），
// 所以注册信息必须落到普通变量，不能依赖 mock.calls 或 toHaveBeenCalledWith。
let registeredName = ''
let authSigExt: AuthSigExtension

const registerExtension = vi.fn((name: string, ext: AuthSigExtension) => {
  registeredName = name
  authSigExt = ext
})
vi.stubGlobal('htmx', { registerExtension })

await import('../../backend/static/js/htmx-auth-sig.js')

/** 构造带响应头的伪 Response（代码只读 status 与 headers.get） */
function makeResponse(headers: Record<string, string>, status = 200) {
  return { status, headers: new Headers(headers) } as unknown as Response
}

const SIG = 'sig-abc123'

beforeEach(() => {
  localStorage.clear()
})

describe('auth-sig 扩展注册', () => {
  it('以 auth-sig 名称注册，并提供全部三个钩子', () => {
    expect(registeredName).toBe('auth-sig')

    expect(typeof authSigExt.init).toBe('function')
    expect(typeof authSigExt.htmx_config_request).toBe('function')
    expect(typeof authSigExt.htmx_after_request).toBe('function')
  })

  it('init 接收 internalAPI 且不抛错', () => {
    expect(() => authSigExt.init({ version: '4.0' })).not.toThrow()
  })
})

describe('htmx_config_request（指纹注入）', () => {
  it('localStorage 有指纹时注入 HX-If-Match 请求头', () => {
    localStorage.setItem('hx-global-sig', SIG)
    const request: { headers?: Record<string, string> } = {}

    authSigExt.htmx_config_request(null, { ctx: { request } })

    expect(request.headers?.['HX-If-Match']).toBe(SIG)
  })

  it('localStorage 无指纹时不设置请求头', () => {
    const request: { headers?: Record<string, string> } = {}

    authSigExt.htmx_config_request(null, { ctx: { request } })

    expect(request.headers).toBeUndefined()
  })

  it('request.headers 已存在时合并而非覆盖', () => {
    localStorage.setItem('hx-global-sig', SIG)
    const request = { headers: { 'X-Existing': 'keep' } }

    authSigExt.htmx_config_request(null, { ctx: { request } })

    expect(request.headers['X-Existing']).toBe('keep')
    expect(request.headers['HX-If-Match']).toBe(SIG)
  })

  it('detail.ctx.request 缺失时静默返回', () => {
    localStorage.setItem('hx-global-sig', SIG)

    expect(() => authSigExt.htmx_config_request(null, { ctx: {} })).not.toThrow()
    expect(() => authSigExt.htmx_config_request(null, {})).not.toThrow()
  })

  it('内部抛错时进入 catch 分支并吞掉异常', () => {
    const errSpy = vi.spyOn(console, 'error').mockImplementation(() => {})
    // 访问 detail.ctx 时抛错，强制进入 try/catch 的 catch 分支
    const detail = {
      get ctx(): unknown {
        throw new Error('ctx boom')
      },
    }

    expect(() => authSigExt.htmx_config_request(null, detail)).not.toThrow()
    expect(errSpy).toHaveBeenCalled()

    errSpy.mockRestore()
  })
})

describe('htmx_after_request（指纹回写）', () => {
  it('状态 200 且带 HX-Content-Sig 时更新 localStorage', () => {
    authSigExt.htmx_after_request(null, {
      ctx: { response: makeResponse({ 'HX-Content-Sig': 'new-sig' }, 200) },
    })

    expect(localStorage.getItem('hx-global-sig')).toBe('new-sig')
  })

  it('小写的 hx-content-sig 同样被识别', () => {
    authSigExt.htmx_after_request(null, {
      ctx: { response: makeResponse({ 'hx-content-sig': 'lower-sig' }, 200) },
    })

    expect(localStorage.getItem('hx-global-sig')).toBe('lower-sig')
  })

  it('状态 200 但没有指纹头时不改动 localStorage', () => {
    localStorage.setItem('hx-global-sig', SIG)

    authSigExt.htmx_after_request(null, { ctx: { response: makeResponse({}, 200) } })

    expect(localStorage.getItem('hx-global-sig')).toBe(SIG)
  })

  it('状态 204 时保持现状', () => {
    localStorage.setItem('hx-global-sig', SIG)

    authSigExt.htmx_after_request(null, {
      ctx: { response: makeResponse({ 'HX-Content-Sig': 'ignored' }, 204) },
    })

    expect(localStorage.getItem('hx-global-sig')).toBe(SIG)
  })

  it('detail.ctx.response 缺失时静默返回', () => {
    expect(() => authSigExt.htmx_after_request(null, { ctx: {} })).not.toThrow()
    expect(() => authSigExt.htmx_after_request(null, {})).not.toThrow()
  })

  it('读响应头抛错时进入 catch 分支并吞掉异常', () => {
    const badRes = {
      status: 200,
      headers: {
        get() {
          throw new Error('headers boom')
        },
      },
    } as unknown as Response
    const errSpy = vi.spyOn(console, 'error').mockImplementation(() => {})

    expect(() =>
      authSigExt.htmx_after_request(null, { ctx: { response: badRes } }),
    ).not.toThrow()
    expect(errSpy).toHaveBeenCalled()

    errSpy.mockRestore()
  })
})
