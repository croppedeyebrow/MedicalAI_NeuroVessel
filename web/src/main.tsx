/**
 * 파일: web/src/main.tsx
 * 목적: React 루트를 만든다.
 * 기능: #root 에 App 을 마운트
 * 연관:
 *   - web/index.html — #root
 *   - web/src/App.tsx — 마운트 대상
 *   - web/src/index.css — 기본 글자
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'

const root = document.getElementById('root')
if (!root) {
  throw new Error('root 요소가 없다')
}

createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
