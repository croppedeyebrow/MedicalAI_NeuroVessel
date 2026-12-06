// 파일: db/doc.go
// 목적: 마이그레이션 패키지의 설명을 한 곳에 둔다.
// 기능: package db 문서 주석
// 연관:
//   - db/migrations.go — Up·Down·Version
//   - db/migrations/0001_platform.up.sql — 적용되는 스키마
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: REQ-AUD-001(골격) / HAZ-11 / TST-SYS-001~003

// Package db 는 실행 파일에 포함된 SQL 마이그레이션을 적용한다.
package db
