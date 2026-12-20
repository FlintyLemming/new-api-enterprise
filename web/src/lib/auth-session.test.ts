/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { QueryClient } from '@tanstack/react-query'
import { isRedirect } from '@tanstack/react-router'
import { AxiosHeaders } from 'axios'
import { toast } from 'sonner'
import { afterEach, describe, expect, test, vi } from 'vitest'

import { Route as AuthenticatedRoute } from '@/routes/_authenticated/route'

import { useAuthStore, type AuthBundle } from '../stores/auth-store'
import {
  applyAuthBundle,
  applyAuthRotation,
  bootstrapAuthentication,
  clearAuthenticatedClientState,
  clearAuthentication,
  createRefreshRunner,
  isAuthBundle,
  parseRetryAfterMs,
  refreshAuthentication,
  resolveAuthentication,
  type AuthRefreshRuntime,
} from './auth-session'
import { getServerErrorStatus } from './server-error-message'

const bundle: AuthBundle = {
  access_token: 'access-token',
  token_type: 'Bearer',
  access_expires_at: Math.floor(Date.now() / 1000) + 600,
  user: {
    id: 42,
    username: 'test-user',
    role: 1,
  },
  session: {
    sid: 'session-a',
    current: true,
    login_method: 'password',
    ip: '127.0.0.1',
    user_agent: 'test',
    created_at: 100,
    last_active_at: 100,
    expires_at: 1000,
  },
}

afterEach(() => {
  clearAuthentication(false, 'idle')
  document.cookie =
    'new_api_has_session=; expires=Thu, 01 Jan 1970 00:00:00 GMT; path=/'
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('authentication session coordination', () => {
  test('bootstrap distinguishes a completed anonymous check from an active session', async () => {
    useAuthStore.getState().auth.reset('complete')
    expect(await bootstrapAuthentication()).toEqual({ kind: 'anonymous' })

    useAuthStore.getState().auth.setBundle(bundle)
    expect(await bootstrapAuthentication()).toEqual({
      kind: 'authenticated',
      bundle,
    })
  })

  test('a session mismatch clears only local state and retries without the stale SID', async () => {
    let expectedSID: string | undefined = bundle.session.sid
    const requestedSIDs: Array<string | undefined> = []
    const clears: Array<[boolean, string | undefined]> = []
    const accepted: AuthBundle[] = []
    const runtime: AuthRefreshRuntime = {
      request: async (sid) => {
        requestedSIDs.push(sid)
        if (requestedSIDs.length === 1) {
          return {
            status: 409,
            data: { code: 'AUTH_SESSION_MISMATCH' },
          }
        }
        return { status: 200, data: { success: true, data: bundle } }
      },
      getExpectedSID: () => expectedSID,
      parseBundle: (value) => (isAuthBundle(value) ? value : null),
      acceptBundle: (acceptedBundle) => accepted.push(acceptedBundle),
      clear: (synchronizeTabs, bootstrapState) => {
        clears.push([synchronizeTabs, bootstrapState])
        expectedSID = undefined
      },
      markTransient: () => undefined,
      wait: async () => undefined,
    }

    const outcome = await createRefreshRunner(runtime)()

    expect(outcome.kind).toBe('authenticated')
    expect(requestedSIDs).toEqual([bundle.session.sid, undefined])
    expect(clears).toEqual([[false, 'idle']])
    expect(accepted).toEqual([bundle])
  })

  test('a rejected refresh confirms anonymous state and synchronizes sign-out', async () => {
    const clears: Array<[boolean, string | undefined]> = []
    const runtime: AuthRefreshRuntime = {
      request: async () => ({ status: 401 }),
      getExpectedSID: () => bundle.session.sid,
      parseBundle: () => null,
      acceptBundle: () => undefined,
      clear: (synchronizeTabs, bootstrapState) => {
        clears.push([synchronizeTabs, bootstrapState])
      },
      markTransient: () => undefined,
      wait: async () => undefined,
    }

    expect(await createRefreshRunner(runtime)()).toEqual({
      kind: 'anonymous',
    })
    expect(clears).toEqual([[true, undefined]])
  })

  test('a temporary refresh failure remains retryable without clearing the session', async () => {
    let transientCount = 0
    let clearCount = 0
    const runtime: AuthRefreshRuntime = {
      request: async () => ({ status: 503, error: new Error('unavailable') }),
      getExpectedSID: () => bundle.session.sid,
      parseBundle: () => null,
      acceptBundle: () => undefined,
      clear: () => {
        clearCount += 1
      },
      markTransient: () => {
        transientCount += 1
      },
      wait: async () => undefined,
    }

    const outcome = await createRefreshRunner(runtime)()

    expect(outcome.kind).toBe('transient_error')
    expect(clearCount).toBe(0)
    expect(transientCount).toBe(1)
  })

  test('a rate limited refresh remains retryable without clearing the session', async () => {
    let transientCount = 0
    let clearCount = 0
    const runtime: AuthRefreshRuntime = {
      request: async () => ({ status: 429 }),
      getExpectedSID: () => bundle.session.sid,
      parseBundle: () => null,
      acceptBundle: () => undefined,
      clear: () => {
        clearCount += 1
      },
      markTransient: () => {
        transientCount += 1
      },
      wait: async () => undefined,
    }

    const outcome = await createRefreshRunner(runtime)()

    expect(outcome.kind).toBe('transient_error')
    expect(clearCount).toBe(0)
    expect(transientCount).toBe(1)
  })

  test('an exhausted refresh race clears the unusable local session', async () => {
    const requestedDelays: number[] = []
    const clears: Array<[boolean, string | undefined]> = []
    const runtime: AuthRefreshRuntime = {
      request: async () => ({
        status: 409,
        data: { code: 'AUTH_REFRESH_RACE' },
      }),
      getExpectedSID: () => bundle.session.sid,
      parseBundle: () => null,
      acceptBundle: () => undefined,
      clear: (synchronizeTabs, bootstrapState) => {
        clears.push([synchronizeTabs, bootstrapState])
      },
      markTransient: () => undefined,
      wait: async (delay) => {
        requestedDelays.push(delay)
      },
    }

    expect(await createRefreshRunner(runtime)()).toEqual({
      kind: 'out_of_sync',
      code: 'AUTH_REFRESH_RACE',
    })
    expect(requestedDelays).toEqual([80, 200, 500])
    expect(clears).toEqual([[false, undefined]])
  })

  test('an unexpected successful response is treated as out of sync', async () => {
    let cleared = false
    const runtime: AuthRefreshRuntime = {
      request: async () => ({ status: 200, data: { success: true } }),
      getExpectedSID: () => bundle.session.sid,
      parseBundle: () => null,
      acceptBundle: () => undefined,
      clear: () => {
        cleared = true
      },
      markTransient: () => undefined,
      wait: async () => undefined,
    }

    expect(await createRefreshRunner(runtime)()).toEqual({
      kind: 'out_of_sync',
      code: 'AUTH_INVALID_REFRESH_RESPONSE',
    })
    expect(cleared).toBe(true)
  })

  test('a refresh response cannot restore credentials after a newer auth operation', async () => {
    let current = true
    let accepted = false
    const runtime: AuthRefreshRuntime = {
      request: async () => {
        current = false
        return { status: 200, data: { success: true, data: bundle } }
      },
      getExpectedSID: () => bundle.session.sid,
      parseBundle: (value) => (isAuthBundle(value) ? value : null),
      acceptBundle: () => {
        accepted = true
      },
      clear: () => undefined,
      markTransient: () => undefined,
      wait: async () => undefined,
      isCurrent: () => current,
    }

    const outcome = await createRefreshRunner(runtime)()

    expect(outcome.kind).toBe('transient_error')
    expect(accepted).toBe(false)
  })

  test('explicit rotations update only the current session', () => {
    useAuthStore.getState().auth.setBundle(bundle)
    applyAuthRotation({
      access_token: 'rotated-token',
      token_type: 'Bearer',
      access_expires_at: bundle.access_expires_at + 60,
      session: { ...bundle.session, last_active_at: 200 },
    })

    expect(useAuthStore.getState().auth.accessToken).toBe('rotated-token')
    expect(useAuthStore.getState().auth.user).toBe(bundle.user)

    expect(() =>
      applyAuthRotation({
        access_token: 'non-bearer-token',
        token_type: 'Custom',
        access_expires_at: bundle.access_expires_at + 120,
        session: bundle.session,
      })
    ).toThrow(/Invalid authentication rotation response/)
    expect(() =>
      applyAuthRotation({
        access_token: 'non-current-token',
        token_type: 'Bearer',
        access_expires_at: bundle.access_expires_at + 120,
        session: { ...bundle.session, current: false },
      })
    ).toThrow(/Invalid authentication rotation response/)

    expect(() =>
      applyAuthRotation({
        access_token: 'wrong-session-token',
        token_type: 'Bearer',
        access_expires_at: bundle.access_expires_at + 120,
        session: { ...bundle.session, sid: 'session-b' },
      })
    ).toThrow(/session mismatch/)
    expect(useAuthStore.getState().auth.accessToken).toBe('rotated-token')
  })

  test('sign-out clears user-scoped query, mutation, and authentication state', () => {
    const queryClient = new QueryClient()
    queryClient.setQueryData(['account', bundle.user.id], {
      username: bundle.user.username,
    })
    queryClient.getMutationCache().build(queryClient, {
      mutationKey: ['account', bundle.user.id, 'update'],
      mutationFn: async () => undefined,
    })
    useAuthStore.getState().auth.setBundle(bundle)
    useAuthStore.getState().auth.setPendingLoginVerification({
      challenge: {
        require_verification: true,
        flow_token: 'pending-flow',
        expires_at: 9999999999,
        methods: [{ method: '2fa', available: true }],
      },
    })

    clearAuthenticatedClientState(queryClient, false)

    expect(queryClient.getQueryCache().getAll().length).toBe(0)
    expect(queryClient.getMutationCache().getAll().length).toBe(0)
    expect(useAuthStore.getState().auth.user).toBe(null)
    expect(useAuthStore.getState().auth.accessToken).toBe(null)
    expect(useAuthStore.getState().auth.session).toBe(null)
    expect(useAuthStore.getState().auth.pendingLoginVerification).toBe(null)
    expect(useAuthStore.getState().auth.bootstrapState).toBe('complete')

    const nextBundle: AuthBundle = {
      ...bundle,
      access_token: 'next-user-token',
      user: { id: 84, username: 'next-user', role: 1 },
      session: { ...bundle.session, sid: 'session-b' },
    }
    useAuthStore.getState().auth.setBundle(nextBundle)
    expect(queryClient.getQueryData(['account', bundle.user.id])).toBe(
      undefined
    )
  })

  test('parses Retry-After headers from AxiosHeaders and plain objects for delta-seconds and HTTP-dates', () => {
    const now = Date.parse('Sun, 20 Dec 2026 07:00:00 GMT')

    expect(
      parseRetryAfterMs(new AxiosHeaders({ 'Retry-After': '15' }), now)
    ).toBe(15_000)
    expect(parseRetryAfterMs({ 'Retry-After': '0' }, now)).toBe(0)
    expect(parseRetryAfterMs({ 'retry-after': 600 }, now)).toBe(600_000)
    expect(
      parseRetryAfterMs({ 'Retry-After': 'Sun, 20 Dec 2026 07:00:12 GMT' }, now)
    ).toBe(12_000)
    expect(
      parseRetryAfterMs({ 'Retry-After': 'Sun, 20 Dec 2026 06:59:50 GMT' }, now)
    ).toBe(0)
    expect(parseRetryAfterMs({ 'Retry-After': 'invalid' }, now)).toBeUndefined()
    expect(parseRetryAfterMs({ 'Retry-After': '-5' }, now)).toBeUndefined()
    expect(parseRetryAfterMs({ 'Retry-After': '0.5' }, now)).toBeUndefined()
    expect(parseRetryAfterMs({}, now)).toBeUndefined()
    expect(parseRetryAfterMs(undefined, now)).toBeUndefined()
  })

  test('stops a 4-call refresh cascade after HTTP 429, keeps bootstrapState idle, preserves session, and retries once cooldown expires', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-20T07:00:00.000Z'))
    document.cookie = 'new_api_has_session=1; path=/'

    const expiredBundle: AuthBundle = {
      ...bundle,
      access_expires_at: Math.floor(Date.now() / 1000) - 60,
    }
    const freshBundle: AuthBundle = {
      ...bundle,
      access_token: 'refreshed-access-token',
      access_expires_at: Math.floor(Date.now() / 1000) + 600,
    }
    useAuthStore.getState().auth.setBundle(expiredBundle)

    let responseStatus = 429
    let responseHeaders = 'Retry-After: 15\r\n'
    let responseBody = ''
    const open = vi.spyOn(XMLHttpRequest.prototype, 'open')
    vi.spyOn(
      XMLHttpRequest.prototype,
      'getAllResponseHeaders'
    ).mockImplementation(() => responseHeaders)
    vi.spyOn(XMLHttpRequest.prototype, 'send').mockImplementation(function (
      this: XMLHttpRequest
    ) {
      Object.defineProperties(this, {
        status: { value: responseStatus, configurable: true },
        statusText: {
          value: responseStatus === 200 ? 'OK' : 'Too Many Requests',
          configurable: true,
        },
        responseText: { value: responseBody, configurable: true },
        readyState: { value: 4, configurable: true },
      })
      this.onloadend?.(new ProgressEvent('loadend'))
    })

    const outcomes = [
      await bootstrapAuthentication(),
      await resolveAuthentication(),
      await bootstrapAuthentication(),
      await resolveAuthentication(),
    ]

    expect(open).toHaveBeenCalledTimes(1)
    expect(open.mock.calls[0]?.[1]).toBe('/api/user/auth/refresh')
    for (const outcome of outcomes) {
      expect(outcome.kind).toBe('transient_error')
      if (outcome.kind === 'transient_error') {
        expect(getServerErrorStatus(outcome.error)).toBe(429)
      }
    }
    expect(useAuthStore.getState().auth.bootstrapState).toBe('idle')
    expect(useAuthStore.getState().auth.user).toEqual(expiredBundle.user)
    expect(useAuthStore.getState().auth.session).toEqual(expiredBundle.session)

    vi.advanceTimersByTime(14_999)
    expect((await resolveAuthentication()).kind).toBe('transient_error')
    expect(open).toHaveBeenCalledTimes(1)
    expect(useAuthStore.getState().auth.bootstrapState).toBe('idle')

    responseStatus = 200
    responseHeaders = ''
    responseBody = JSON.stringify({ success: true, data: freshBundle })
    vi.advanceTimersByTime(1)

    expect(await resolveAuthentication()).toEqual({
      kind: 'authenticated',
      bundle: freshBundle,
    })
    expect(open).toHaveBeenCalledTimes(2)
  })

  test.each([
    {
      label: 'minimum 1s clamp for Retry-After: 0',
      header: 'Retry-After: 0\r\n',
      expectedMs: 1_000,
    },
    {
      label: 'default 10s when Retry-After is absent',
      header: '',
      expectedMs: 10_000,
    },
    {
      label: 'maximum 30s clamp for Retry-After: 600',
      header: 'Retry-After: 600\r\n',
      expectedMs: 30_000,
    },
    {
      label: 'HTTP-date Retry-After within bounds',
      header: 'Retry-After: Sun, 20 Dec 2026 07:00:12 GMT\r\n',
      expectedMs: 12_000,
    },
  ])('applies $label to refresh cooldown', async ({ header, expectedMs }) => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-20T07:00:00.000Z'))

    const open = vi.spyOn(XMLHttpRequest.prototype, 'open')
    vi.spyOn(XMLHttpRequest.prototype, 'getAllResponseHeaders').mockReturnValue(
      header
    )
    vi.spyOn(XMLHttpRequest.prototype, 'send').mockImplementation(function (
      this: XMLHttpRequest
    ) {
      Object.defineProperties(this, {
        status: { value: 429, configurable: true },
        statusText: { value: 'Too Many Requests', configurable: true },
        responseText: { value: '', configurable: true },
        readyState: { value: 4, configurable: true },
      })
      this.onloadend?.(new ProgressEvent('loadend'))
    })

    await refreshAuthentication()
    expect(open).toHaveBeenCalledTimes(1)

    vi.advanceTimersByTime(expectedMs - 1)
    await refreshAuthentication()
    expect(open).toHaveBeenCalledTimes(1)

    vi.advanceTimersByTime(1)
    await refreshAuthentication()
    expect(open).toHaveBeenCalledTimes(2)
  })

  test('clears refresh rate-limit cooldown immediately on applyAuthBundle and clearAuthentication', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-20T07:00:00.000Z'))

    const open = vi.spyOn(XMLHttpRequest.prototype, 'open')
    vi.spyOn(XMLHttpRequest.prototype, 'getAllResponseHeaders').mockReturnValue(
      'Retry-After: 30\r\n'
    )
    vi.spyOn(XMLHttpRequest.prototype, 'send').mockImplementation(function (
      this: XMLHttpRequest
    ) {
      Object.defineProperties(this, {
        status: { value: 429, configurable: true },
        statusText: { value: 'Too Many Requests', configurable: true },
        responseText: { value: '', configurable: true },
        readyState: { value: 4, configurable: true },
      })
      this.onloadend?.(new ProgressEvent('loadend'))
    })

    await refreshAuthentication()
    expect(open).toHaveBeenCalledTimes(1)

    applyAuthBundle(bundle, false)
    await refreshAuthentication()
    expect(open).toHaveBeenCalledTimes(2)

    clearAuthentication(false, 'idle')
    await refreshAuthentication()
    expect(open).toHaveBeenCalledTimes(3)
  })

  test('fails closed and shows a single Too many requests toast when _authenticated route encounters HTTP 429', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-20T07:00:00.000Z'))
    document.cookie = 'new_api_has_session=1; path=/'

    const open = vi.spyOn(XMLHttpRequest.prototype, 'open')
    vi.spyOn(XMLHttpRequest.prototype, 'getAllResponseHeaders').mockReturnValue(
      'Retry-After: 15\r\n'
    )
    vi.spyOn(XMLHttpRequest.prototype, 'send').mockImplementation(function (
      this: XMLHttpRequest
    ) {
      Object.defineProperties(this, {
        status: { value: 429, configurable: true },
        statusText: { value: 'Too Many Requests', configurable: true },
        responseText: { value: '', configurable: true },
        readyState: { value: 4, configurable: true },
      })
      this.onloadend?.(new ProgressEvent('loadend'))
    })
    const notify = vi.spyOn(toast, 'error').mockReturnValue('rate-limit-toast')

    await bootstrapAuthentication()

    const beforeLoad = AuthenticatedRoute.options.beforeLoad
    expect(beforeLoad).toBeDefined()

    const runBeforeLoad = async () => {
      try {
        await beforeLoad?.({
          location: { href: '/dashboard' },
        } as Parameters<NonNullable<typeof beforeLoad>>[0])
        return null
      } catch (thrown: unknown) {
        return thrown
      }
    }

    const firstRedirect = await runBeforeLoad()
    const secondRedirect = await runBeforeLoad()

    expect(isRedirect(firstRedirect)).toBe(true)
    expect(firstRedirect).toMatchObject({
      options: {
        to: '/sign-in',
        search: { redirect: '/dashboard' },
      },
    })
    expect(isRedirect(secondRedirect)).toBe(true)
    expect(useAuthStore.getState().auth.user).toBeNull()
    expect(useAuthStore.getState().auth.accessToken).toBeNull()
    expect(open).toHaveBeenCalledTimes(1)
    expect(notify.mock.calls.map(([message]) => message)).toEqual([
      'Too many requests',
    ])
  })

  test('does not arm refresh cooldown when a 429 response is superseded by a newer auth operation', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-20T07:00:00.000Z'))

    const pendingFinishes: Array<() => void> = []
    let callCount = 0
    const open = vi.spyOn(XMLHttpRequest.prototype, 'open')
    vi.spyOn(XMLHttpRequest.prototype, 'getAllResponseHeaders').mockReturnValue(
      'Retry-After: 30\r\n'
    )
    vi.spyOn(XMLHttpRequest.prototype, 'send').mockImplementation(function (
      this: XMLHttpRequest
    ) {
      callCount += 1
      const finish = () => {
        Object.defineProperties(this, {
          status: { value: 429, configurable: true },
          statusText: { value: 'Too Many Requests', configurable: true },
          responseText: { value: '', configurable: true },
          readyState: { value: 4, configurable: true },
        })
        this.onloadend?.(new ProgressEvent('loadend'))
      }
      if (callCount === 1) {
        pendingFinishes.push(finish)
        return
      }
      finish()
    })

    const firstRefresh = refreshAuthentication()
    clearAuthentication(false, 'idle')
    expect(pendingFinishes).toHaveLength(1)
    pendingFinishes[0]?.()

    const firstOutcome = await firstRefresh
    expect(firstOutcome.kind).toBe('transient_error')
    expect(open).toHaveBeenCalledTimes(1)

    await refreshAuthentication()
    expect(open).toHaveBeenCalledTimes(2)
  })

  test('skips navigator.locks during an active 429 refresh cooldown', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-20T07:00:00.000Z'))

    const requestLock = vi.fn(
      <T>(
        _name: string,
        _options: LockOptions,
        callback: LockGrantedCallback<T>
      ) => Promise.resolve(callback(null))
    )
    const originalLocks = Object.getOwnPropertyDescriptor(navigator, 'locks')
    Object.defineProperty(navigator, 'locks', {
      configurable: true,
      value: { request: requestLock },
    })

    try {
      vi.spyOn(
        XMLHttpRequest.prototype,
        'getAllResponseHeaders'
      ).mockReturnValue('Retry-After: 15\r\n')
      vi.spyOn(XMLHttpRequest.prototype, 'send').mockImplementation(function (
        this: XMLHttpRequest
      ) {
        Object.defineProperties(this, {
          status: { value: 429, configurable: true },
          statusText: { value: 'Too Many Requests', configurable: true },
          responseText: { value: '', configurable: true },
          readyState: { value: 4, configurable: true },
        })
        this.onloadend?.(new ProgressEvent('loadend'))
      })

      await refreshAuthentication()
      await refreshAuthentication()
      expect(requestLock).toHaveBeenCalledTimes(1)
    } finally {
      if (originalLocks) {
        Object.defineProperty(navigator, 'locks', originalLocks)
      } else {
        Reflect.deleteProperty(navigator, 'locks')
      }
    }
  })

  test('redirects without showing a toast when _authenticated route receives HTTP 401', async () => {
    vi.spyOn(XMLHttpRequest.prototype, 'send').mockImplementation(function (
      this: XMLHttpRequest
    ) {
      Object.defineProperties(this, {
        status: { value: 401, configurable: true },
        statusText: { value: 'Unauthorized', configurable: true },
        responseText: { value: '', configurable: true },
        readyState: { value: 4, configurable: true },
      })
      this.onloadend?.(new ProgressEvent('loadend'))
    })
    const notify = vi.spyOn(toast, 'error').mockReturnValue('unused-toast')

    const beforeLoad = AuthenticatedRoute.options.beforeLoad
    let thrown: unknown = null
    try {
      await beforeLoad?.({
        location: { href: '/dashboard' },
      } as Parameters<NonNullable<typeof beforeLoad>>[0])
    } catch (error: unknown) {
      thrown = error
    }

    expect(isRedirect(thrown)).toBe(true)
    expect(notify).not.toHaveBeenCalled()
  })
})
