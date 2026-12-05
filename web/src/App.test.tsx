/**
 * 파일: web/src/App.test.tsx
 * 목적: 빈 화면이 NeuroVessel 이름을 보여 주는지 증명한다.
 * 기능: 이름 표시 시험
 * 연관:
 *   - web/src/App.tsx — 시험 대상
 *   - web/src/test/setup.ts — jest-dom
 *   - web/vite.config.ts — Vitest 설정
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import App from './App.tsx'

describe('App', () => {
  it('연구용 이름을 보여 준다', () => {
    render(<App />)
    expect(screen.getByRole('heading', { name: 'NeuroVessel' })).toBeInTheDocument()
  })
})
