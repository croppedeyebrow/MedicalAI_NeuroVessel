/**
 * 파일: web/src/App.tsx
 * 목적: 상태 표시줄 아래 연구용 고지를 보여 준다.
 * 기능: App — QueryClient, Layout, 이름
 * 연관:
 *   - web/src/main.tsx — 이 컴포넌트를 마운트
 *   - web/src/app/Layout.tsx — 상태 표시줄
 *   - web/src/components/StatusBar.tsx — 상단 상태
 *   - web/src/App.test.tsx — 이름 표시 시험
 *   - web/src/index.css — 기본 글자
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */

import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Layout } from './app/Layout.tsx'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: { retry: false, refetchOnWindowFocus: false },
  },
})

export default function App() {
  return (
    <QueryClientProvider client={queryClient}>
      <Layout>
        <h1>NeuroVessel</h1>
        <p>연구용 판독 보조. 의료기기가 아니며 진단에 쓰지 않는다.</p>
      </Layout>
    </QueryClientProvider>
  )
}
