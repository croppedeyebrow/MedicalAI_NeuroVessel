/**
 * 파일: web/src/components/StatusBar.test.tsx
 * 목적: AI 노드 장애와 worker 없음·1대 문구, 클릭 안내가 상태 JSON 대로 보이는지 증명한다.
 * 기능:
 *   - AI 노드 장애
 *   - worker 없음과 운영 안내
 *   - worker 1대와 서버 시각
 * 연관:
 *   - web/src/components/StatusBar.tsx — 시험 대상
 *   - web/src/lib/api.ts — SystemStatus
 *   - web/src/lib/eventInvalidation.ts — heartbeat 가 상태 쿼리를 갱신
 *   - internal/app/system_handlers.go — 같은 JSON
 *   - web/src/test/setup.ts — jest-dom
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: HAZ-11 / TST-SYS-002 / TST-SYS-003
 */

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { SystemStatus } from '../lib/api.ts'
import { invalidateForEvent } from '../lib/eventInvalidation.ts'
import { StatusBar } from './StatusBar.tsx'

afterEach(() => {
  vi.unstubAllGlobals()
})

function renderBar(status: SystemStatus, live = true) {
  vi.stubGlobal(
    'fetch',
    vi.fn(async () => new Response(JSON.stringify(status), { status: 200 })),
  )
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <StatusBar live={live} />
    </QueryClientProvider>,
  )
}

function status(patch: Partial<SystemStatus>): SystemStatus {
  return {
    server_time: '2026-12-06T05:03:21Z',
    version: { sw: '0.0.0-dev', git: 'dev' },
    db: { ok: true },
    pacs: { ok: true, latency_ms: 12 },
    ainode: { ok: true, latency_ms: 9 },
    workers: [{ worker_id: 'host:1', alive: true, seen_sec: 3 }],
    cache: { 'pacs:health': { hits: 1, misses: 1 } },
    ...patch,
  }
}

describe('StatusBar', () => {
  it('AI 노드가 죽으면 장애로 보여 준다', async () => {
    renderBar(status({ ainode: { ok: false, latency_ms: 3000 } }), false)
    expect(await screen.findByText('AI 노드 장애')).toBeInTheDocument()
    expect(screen.getByText('PACS 정상 12ms')).toBeInTheDocument()
    expect(screen.getByText('실시간 끊김')).toBeInTheDocument()
  })

  it('worker 가 없으면 마지막 시각과 운영 안내를 보여 준다', async () => {
    renderBar(
      status({
        workers: [{ worker_id: 'host:1', alive: false, seen_sec: 41 }],
      }),
    )
    const button = await screen.findByRole('button', { name: 'worker 없음 (마지막 41초 전)' })
    fireEvent.click(button)
    expect(screen.getByText(/다시 실행하세요/)).toBeInTheDocument()
  })

  it('살아 있는 worker 한 대와 서버 시각을 보여 준다', async () => {
    renderBar(status({}))
    expect(await screen.findByRole('button', { name: 'worker 1대 (3초 전)' })).toBeInTheDocument()
    expect(screen.getByText('DB 정상')).toBeInTheDocument()
    expect(screen.getByText('서버 14:03:21')).toBeInTheDocument()
    expect(screen.getByText('실시간 연결됨')).toBeInTheDocument()
  })

  it('heartbeat 는 상태 쿼리를 무효화한다', () => {
    const client = new QueryClient()
    const spy = vi.spyOn(client, 'invalidateQueries')
    invalidateForEvent(client, 'system.heartbeat')
    invalidateForEvent(client, 'worker.changed')
    expect(spy).toHaveBeenCalledTimes(2)
  })
})
