/**
 * 파일: web/src/lib/sse.ts
 * 목적: EventSource 로 /api/v1/events 를 읽고, 끊기면 1·2·4·8초 뒤에 다시 붙는다.
 * 기능:
 *   - startEventStream: 연결 여부 콜백, 재연결 시 쿼리 전체 무효화
 * 연관:
 *   - web/src/lib/eventInvalidation.ts — 이벤트별·전체 무효화
 *   - web/src/app/Layout.tsx — 마운트할 때 시작
 *   - internal/app/router.go — GET /api/v1/events
 *   - internal/platform/sse/hub.go — system.heartbeat
 *   - internal/platform/bus/listener.go — worker.changed
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: HAZ-11 / TST-SYS-001
 */

import type { QueryClient } from '@tanstack/react-query'
import { invalidateAll, invalidateForEvent } from './eventInvalidation.ts'

const delays = [1000, 2000, 4000, 8000]

export function startEventStream(
  client: QueryClient,
  onLive: (live: boolean) => void,
): () => void {
  if (typeof EventSource === 'undefined') {
    onLive(false)
    return () => {}
  }
  let stopped = false
  let source: EventSource | null = null
  let attempt = 0
  let timer = 0

  const open = () => {
    if (stopped) {
      return
    }
    source = new EventSource('/api/v1/events')
    source.onopen = () => {
      attempt = 0
      onLive(true)
    }
    source.onerror = () => {
      onLive(false)
      source?.close()
      source = null
      invalidateAll(client)
      const wait = delays[Math.min(attempt, delays.length - 1)] ?? 8000
      attempt += 1
      timer = window.setTimeout(open, wait)
    }
    source.addEventListener('system.heartbeat', () => {
      invalidateForEvent(client, 'system.heartbeat')
    })
    source.addEventListener('worker.changed', () => {
      invalidateForEvent(client, 'worker.changed')
    })
  }

  open()
  return () => {
    stopped = true
    window.clearTimeout(timer)
    source?.close()
    onLive(false)
  }
}
