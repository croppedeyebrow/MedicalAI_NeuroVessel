// 파일: cmd/neurovessel/doc.go
// 목적: neurovessel 실행 파일의 패키지 설명을 한 곳에 둔다.
// 기능: package main 문서 주석
// 연관:
//   - cmd/neurovessel/main.go — 하위 명령 분기
//   - cmd/neurovessel/serve.go — HTTP 서버
//   - cmd/neurovessel/migrate.go — 마이그레이션
//   - cmd/neurovessel/main_test.go — help 출력 시험
//   - Taskfile.yml — task dev 가 이 패키지를 실행
//   - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
//   - 요구사항: 없음 (기반 코드)

// Package main 은 NeuroVessel 실행 파일이다. 하위 명령 분기는 main.go 의 Run 이 한다.
package main
