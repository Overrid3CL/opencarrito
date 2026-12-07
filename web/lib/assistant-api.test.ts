import { describe, expect, it, vi } from 'vitest'
import {
  AssistantApiError,
  assistantErrorMessage,
  generateDraft,
  isRetryableAssistantError,
} from '@/lib/assistant-api'

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const params = { useCase: 'client_summary', referenceId: 'c1', csrfToken: 'tok' } as const

describe('generateDraft', () => {
  it('posts JSON with the CSRF header and returns text and disclaimer', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(200, { text: 'Hola', disclaimer: 'IA' }))
    const draft = await generateDraft(params, fetchMock as unknown as typeof fetch)

    expect(draft).toEqual({ text: 'Hola', disclaimer: 'IA' })
    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/assistant/generate')
    expect(init.method).toBe('POST')
    expect((init.headers as Record<string, string>)['X-CSRF-Token']).toBe('tok')
    expect(JSON.parse(init.body as string)).toEqual({ useCase: 'client_summary', referenceId: 'c1' })
  })

  it('omits an empty disclaimer', async () => {
    const f = vi.fn().mockResolvedValue(jsonResponse(200, { text: 'x', disclaimer: '' }))
    expect((await generateDraft(params, f as unknown as typeof fetch)).disclaimer).toBeUndefined()
  })

  it('maps backend errors to AssistantApiError with the server message', async () => {
    const f = vi
      .fn()
      .mockResolvedValue(jsonResponse(429, { error: 'monthly_cap_reached', message: 'Tope alcanzado.' }))
    const err = await generateDraft(params, f as unknown as typeof fetch).catch((e) => e)
    expect(err).toBeInstanceOf(AssistantApiError)
    expect(err.code).toBe('monthly_cap_reached')
    expect(err.status).toBe(429)
    expect(assistantErrorMessage(err)).toBe('Tope alcanzado.')
    expect(isRetryableAssistantError(err)).toBe(false)
  })

  it('falls back to a generic error for non-JSON failures', async () => {
    const f = vi.fn().mockResolvedValue(new Response('<html>bad gateway</html>', { status: 502 }))
    const err = await generateDraft(params, f as unknown as typeof fetch).catch((e) => e)
    expect(err.code).toBe('http_502')
    expect(isRetryableAssistantError(err)).toBe(true)
    expect(assistantErrorMessage(err)).toMatch(/No se pudo generar/)
  })

  it('reports network failures and empty bodies', async () => {
    const down = vi.fn().mockRejectedValue(new TypeError('failed to fetch'))
    const netErr = await generateDraft(params, down as unknown as typeof fetch).catch((e) => e)
    expect(netErr.code).toBe('network')

    const empty = vi.fn().mockResolvedValue(jsonResponse(200, { text: '   ' }))
    const emptyErr = await generateDraft(params, empty as unknown as typeof fetch).catch((e) => e)
    expect(emptyErr.code).toBe('empty')
  })

  it('lets aborts through untouched', async () => {
    const abort = new DOMException('aborted', 'AbortError')
    const f = vi.fn().mockRejectedValue(abort)
    await expect(generateDraft(params, f as unknown as typeof fetch)).rejects.toBe(abort)
  })
})

describe('assistantErrorMessage', () => {
  it('uses a generic message for unexpected errors', () => {
    expect(assistantErrorMessage(new Error('boom'))).toMatch(/No se pudo generar/)
    expect(isRetryableAssistantError(new Error('boom'))).toBe(true)
  })
})
