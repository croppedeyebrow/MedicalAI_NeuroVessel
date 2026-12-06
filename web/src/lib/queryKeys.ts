/**
 * 파일: web/src/lib/queryKeys.ts
 * 목적: 화면 쿼리 키를 한 곳에 모아 무효화와 조회가 같은 키를 쓰게 한다.
 * 기능: systemStatusKey
 * 연관:
 *   - web/src/components/StatusBar.tsx — ['system','status']
 *   - web/src/lib/eventInvalidation.ts — 같은 키를 무효화
 *   - internal/app/system_handlers.go — 이 키가 읽는 API
 *   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
 *   - 요구사항: HAZ-11 / TST-SYS-002 / TST-SYS-003
 */

export const systemStatusKey = ['system', 'status'] as const
