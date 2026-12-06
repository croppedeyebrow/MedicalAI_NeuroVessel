/**
 * 파일: web/src/lib/eventInvalidation.ts
 * 목적: SSE 이벤트가 도착하면 그에 해당하는 쿼리만 다시 읽게 한다.
 * 기능:
 *   - invalidateForEvent: system.heartbeat·worker.changed → 상태 쿼리
 *   - invalidateAll: 재연결 때 전체
 * 연관:
 *   - web/src/lib/queryKeys.ts — systemStatusKey
 *   - web/src/lib/sse.ts — 이 함수를 부른다
 *   - internal/platform/sse/hub.go — system.heartbeat
 *   - internal/platform/bus/event.go — worker.changed
 *   - worker/nvworker/heartbeat.py — worker.changed 발행
 *   - web/src/components/StatusBar.tsx — 무효화되면 다시 그린다
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: HAZ-11 / TST-SYS-001 / TST-SYS-003
 */

import type { QueryClient } from '@tanstack/react-query'
import { systemStatusKey } from './queryKeys.ts'

const refreshStatus = new Set(['system.heartbeat', 'worker.changed'])

export function invalidateForEvent(client: QueryClient, eventType: string): void {
  if (refreshStatus.has(eventType)) {
    void client.invalidateQueries({ queryKey: systemStatusKey })
  }
}

export function invalidateAll(client: QueryClient): void {
  void client.invalidateQueries()
}
