/**
 * 파일: web/src/app/Layout.tsx
 * 목적: 상태 표시줄을 모든 화면 위에 두고 SSE 연결을 연다.
 * 기능:
 *   - Layout: StatusBar + 본문
 *   - useLiveFlag: startEventStream
 * 연관:
 *   - web/src/components/StatusBar.tsx — 상단 막대
 *   - web/src/lib/sse.ts — /api/v1/events
 *   - web/src/App.tsx — Layout 으로 본문을 감싼다
 *   - internal/platform/sse/hub.go — system.heartbeat
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: HAZ-11 / TST-SYS-001~003
 */

import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useState, type ReactNode } from 'react'
import { StatusBar } from '../components/StatusBar.tsx'
import { startEventStream } from '../lib/sse.ts'

export function Layout({ children }: { children: ReactNode }) {
  const live = useLiveFlag()
  return (
    <>
      <StatusBar live={live} />
      <main>{children}</main>
    </>
  )
}

function useLiveFlag(): boolean {
  const client = useQueryClient()
  const [live, setLive] = useState(false)
  useEffect(() => startEventStream(client, setLive), [client])
  return live
}
