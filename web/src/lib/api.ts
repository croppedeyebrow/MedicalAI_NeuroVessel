/**
 * 파일: web/src/lib/api.ts
 * 목적: JSON API 를 읽고, problem+json 을 ApiError 로 바꾼다.
 * 기능:
 *   - ApiError: status, code, reasons
 *   - apiGet: 401 이면 /login 으로 보낸다
 *   - SystemStatus: 상태 API 본문
 * 연관:
 *   - internal/platform/httpx/problem.go — problem+json
 *   - internal/app/system_handlers.go — /api/v1/system/status
 *   - web/src/components/StatusBar.tsx — apiGet
 *   - web/vite.config.ts — /api 프록시
 *   - (예정 W01-03) web/src/app — /login 화면
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: HAZ-11 / TST-SYS-002 / TST-SYS-003
 */

export type ApiReason = {
  code: string
  message: string
}

export class ApiError extends Error {
  readonly status: number
  readonly code: string
  readonly reasons: ApiReason[]

  constructor(status: number, code: string, message: string, reasons: ApiReason[]) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.reasons = reasons
  }
}

export type WorkerStatus = {
  worker_id: string
  alive: boolean
  seen_sec: number
}

export type SystemStatus = {
  server_time: string
  version: { sw: string; git: string }
  db: { ok: boolean }
  pacs: { ok: boolean; latency_ms: number }
  ainode: { ok: boolean; latency_ms: number }
  workers: WorkerStatus[]
  cache: Record<string, { hits: number; misses: number }>
}

type ProblemBody = {
  title?: string
  code?: string
  reasons?: ApiReason[]
}

export async function apiGet<T>(path: string): Promise<T> {
  const response = await fetch(path)
  if (response.ok) {
    return (await response.json()) as T
  }
  let code = 'HTTP_ERROR'
  let message = `요청이 실패했다 (${response.status})`
  let reasons: ApiReason[] = []
  try {
    const body = (await response.json()) as ProblemBody
    if (body.code) {
      code = body.code
    }
    if (body.title) {
      message = body.title
    }
    if (body.reasons) {
      reasons = body.reasons
    }
  } catch {
    // 본문이 JSON 이 아니면 상태 코드만 남긴다.
  }
  if (response.status === 401) {
    window.location.assign('/login')
  }
  throw new ApiError(response.status, code, message, reasons)
}
