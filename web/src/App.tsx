/**
 * 파일: web/src/App.tsx
 * 목적: 빈 NeuroVessel 화면을 보여 준다. 상태 표시줄은 다음 작업에서 붙는다.
 * 기능: App — 이름과 연구용 고지
 * 연관:
 *   - web/src/main.tsx — 이 컴포넌트를 마운트
 *   - web/src/App.test.tsx — 이름 표시 시험
 *   - web/src/index.css — 기본 글자
 *   - (예정 W01-02) web/src/components/StatusBar.tsx — 상태 표시줄
 *   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
 *   - 요구사항: 없음 (기반 코드)
 */

export default function App() {
  return (
    <main>
      <h1>NeuroVessel</h1>
      <p>연구용 판독 보조. 의료기기가 아니며 진단에 쓰지 않는다.</p>
      <p>W01-02에서 상태 표시줄 추가</p>
    </main>
  )
}
