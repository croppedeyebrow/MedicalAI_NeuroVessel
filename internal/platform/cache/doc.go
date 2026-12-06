// 파일: internal/platform/cache/doc.go
// 목적: 캐시 패키지의 설명을 한 곳에 둔다.
// 기능: package cache 문서 주석
// 연관:
//   - internal/platform/cache/cache.go — TTL·singleflight
//   - internal/platform/cache/onevent.go — 재연결 때 전체 무효화
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package cache 는 TTL 과 singleflight 를 가진 메모리 캐시다. 판정 경로는 캐시를 읽지 않는다.
package cache
