// 파일: internal/platform/db/doc.go
// 목적: DB 플랫폼 패키지의 설명을 한 곳에 둔다.
// 기능: package db 문서 주석
// 연관:
//   - internal/platform/db/db.go — 연결 풀과 오류 매핑
//   - internal/platform/db/tx.go — InTx
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

// Package db 는 연결 풀과 트랜잭션 경계를 제공한다. 트랜잭션은 InTx 로만 연다.
package db
