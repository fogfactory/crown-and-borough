import { deployedVersion } from '@/components/VersionBadge'
import { recordApiCall } from '@/lib/bug-report'

export interface TokenProvider {
  getIdToken: () => Promise<string | null>
  /**
   * Sent with every request, e.g. the observer's "view as a house" headers. A
   * function is read at each request, so a changing value needs no new provider.
   */
  headers?: Record<string, string> | (() => Record<string, string>)
}

function providerHeaders(tokenProvider: TokenProvider): Record<string, string> {
  const { headers } = tokenProvider
  return (typeof headers === 'function' ? headers() : headers) ?? {}
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly payload: unknown

  constructor(status: number, code: string, message: string, payload?: unknown) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.payload = payload
  }
}

interface ErrorPayload {
  /** The API names the error code `error`. */
  error?: string
  code?: string
  message?: string
}

function isJsonResponse(response: Response): boolean {
  return response.headers.get('content-type')?.includes('application/json') ?? false
}

/** fetch that also logs the call (method, path, status) for bug reports. */
async function recordedFetch(path: string, init: RequestInit): Promise<Response> {
  const method = init.method ?? 'GET'
  try {
    const response = await fetch(path, init)
    recordApiCall(method, path, response.status)
    return response
  } catch (failure) {
    recordApiCall(method, path, 0)
    throw failure
  }
}

export async function apiRequest<T>(
  tokenProvider: TokenProvider,
  path: string,
  init: RequestInit = {},
): Promise<T> {
  const token = await tokenProvider.getIdToken()
  if (!token) {
    throw new ApiError(401, 'unauthorized', 'an authenticated actor is required')
  }

  const headers = new Headers(init.headers)
  for (const [name, value] of Object.entries(providerHeaders(tokenProvider))) {
    headers.set(name, value)
  }
  headers.set('Authorization', `Bearer ${token}`)
  // The server refuses (client_outdated) a page left open across a deploy.
  headers.set('X-Client-Version', deployedVersion())
  if (init.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const response = await recordedFetch(path, { ...init, headers })
  const payload = isJsonResponse(response)
    ? ((await response.json().catch(() => null)) as unknown)
    : await response.text()

  if (!response.ok) {
    const errorPayload = (payload ?? {}) as ErrorPayload
    throw new ApiError(
      response.status,
      errorPayload.error ?? errorPayload.code ?? 'request_failed',
      errorPayload.message ?? `request failed (${response.status})`,
      payload,
    )
  }

  return payload as T
}

export async function apiTextRequest(
  tokenProvider: TokenProvider,
  path: string,
): Promise<string> {
  const token = await tokenProvider.getIdToken()
  if (!token) {
    throw new ApiError(401, 'unauthorized', 'an authenticated actor is required')
  }

  const response = await recordedFetch(path, {
    headers: { ...providerHeaders(tokenProvider), Authorization: `Bearer ${token}` },
  })
  const text = await response.text()
  if (!response.ok) {
    throw new ApiError(response.status, 'request_failed', text)
  }
  return text
}
