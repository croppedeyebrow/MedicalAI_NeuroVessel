/**
 * 파일: web/src/components/StatusBar.tsx
 * 목적: 모든 화면 위에 DB·PACS·AI 노드·worker·실시간 연결을 고정해서 보여 준다.
 * 기능:
 *   - StatusBar: 상태 쿼리, 장애는 빨강, 정상은 회색 점
 *   - worker 없음은 누르면 운영 안내
 * 연관:
 *   - web/src/lib/api.ts — SystemStatus, apiGet
 *   - web/src/lib/queryKeys.ts — systemStatusKey, staleTime 10초
 *   - web/src/app/Layout.tsx — live 를 넘긴다
 *   - web/src/components/StatusBar.test.tsx — AI 노드 장애, worker 문구
 *   - internal/app/system_handlers.go — JSON
 *   - web/src/index.css — 상태 막대 색
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: HAZ-11 / TST-SYS-002 / TST-SYS-003
 */

import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { apiGet, type SystemStatus, type WorkerStatus } from '../lib/api.ts'
import { systemStatusKey } from '../lib/queryKeys.ts'

const GUIDE = 'worker 프로세스가 응답하지 않습니다. 실행 여부를 확인하고 다시 실행하세요.'

type WorkerLabel = { text: string; down: boolean }

export function StatusBar({ live }: { live: boolean }) {
  const [guide, setGuide] = useState(false)
  const query = useQuery({
    queryKey: systemStatusKey,
    queryFn: () => apiGet<SystemStatus>('/api/v1/system/status'),
    staleTime: 10_000,
    retry: false,
    refetchOnWindowFocus: false,
  })

  if (query.isError || !query.data) {
    return (
      <header className="status-bar">
        <span className="bad">{query.isError ? '상태를 불러오지 못했다' : '상태를 확인하는 중'}</span>
      </header>
    )
  }

  const status = query.data
  const worker = workerLabel(status.workers)
  return (
    <header className="status-bar">
      <span className={status.db.ok ? 'ok' : 'bad'}>{status.db.ok ? 'DB 정상' : 'DB 장애'}</span>
      <span className={status.pacs.ok ? 'ok' : 'bad'}>{nodeText('PACS', status.pacs.ok, status.pacs.latency_ms)}</span>
      <span className={status.ainode.ok ? 'ok' : 'bad'}>
        {nodeText('AI 노드', status.ainode.ok, status.ainode.latency_ms)}
      </span>
      <button
        type="button"
        className={worker.down ? 'bad' : 'ok'}
        onClick={() => {
          if (worker.down) {
            setGuide(true)
          }
        }}
      >
        {worker.text}
      </button>
      <span className={live ? 'ok' : 'bad'}>{live ? '실시간 연결됨' : '실시간 끊김'}</span>
      <span className="ok">서버 {formatServerTime(status.server_time)}</span>
      {guide ? <p>{GUIDE}</p> : null}
    </header>
  )
}

function nodeText(name: string, ok: boolean, latencyMs: number): string {
  if (!ok) {
    return `${name} 장애`
  }
  return `${name} 정상 ${latencyMs}ms`
}

function workerLabel(workers: WorkerStatus[]): WorkerLabel {
  const alive = workers.filter((worker) => worker.alive)
  if (alive.length > 0) {
    const recent = Math.min(...alive.map((worker) => worker.seen_sec))
    return { text: `worker ${alive.length}대 (${recent}초 전)`, down: false }
  }
  if (workers.length === 0) {
    return { text: 'worker 없음', down: true }
  }
  const recent = Math.min(...workers.map((worker) => worker.seen_sec))
  return { text: `worker 없음 (마지막 ${recent}초 전)`, down: true }
}

export function formatServerTime(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return iso
  }
  return new Intl.DateTimeFormat('en-GB', {
    timeZone: 'Asia/Seoul',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hourCycle: 'h23',
  }).format(date)
}
