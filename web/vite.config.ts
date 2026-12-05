/**
 * 파일: web/vite.config.ts
 * 목적: Vite 개발 서버 포트·API 프록시와 Vitest 환경을 고정한다.
 * 기능: 포트 5174, /api·/dicomweb 프록시, jsdom 시험
 * 연관:
 *   - web/package.json — dev·test·typecheck 스크립트
 *   - web/src/test/setup.ts — Vitest 가 jest-dom 을 읽게 한다
 *   - web/src/App.test.tsx — test 가 실행하는 화면 시험
 *   - web/README.md — package.json·tsconfig 설명
 *   - (예정 W01-02) internal/app/router.go — 프록시 대상 neurovessel serve :8090
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5174,
    proxy: {
      '/api': 'http://localhost:8090',
      '/dicomweb': 'http://localhost:8090',
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: './src/test/setup.ts',
  },
})
