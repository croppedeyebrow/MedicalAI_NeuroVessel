/**
 * 파일: web/src/test/setup.ts
 * 목적: Vitest 가 DOM 단언(toBeInTheDocument)을 쓰게 한다.
 * 기능: jest-dom 매처 등록
 * 연관:
 *   - web/vite.config.ts — setupFiles 로 이 파일을 읽음
 *   - web/src/App.test.tsx — 이 매처를 사용
 *   - web/src/components/StatusBar.test.tsx — 이 매처를 사용
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */
import { cleanup } from '@testing-library/react'
import '@testing-library/jest-dom/vitest'
import { afterEach } from 'vitest'

afterEach(() => {
  cleanup()
})
