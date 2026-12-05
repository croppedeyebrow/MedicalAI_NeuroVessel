<!--
파일: web/README.md
목적: 화면 폴더의 도구 형식 파일(package.json, tsconfig, 잠금 파일)이 왜 헤더 주석 없이 있는지 적는다.
기능: 스크립트·타입 검사·프록시 설명
연관:
  - web/package.json — dev, test(vitest run), typecheck(tsc -b)
  - web/package-lock.json — npm ci 가 쓰는 잠금 파일
  - web/tsconfig.json — tsc -b 프로젝트 참조
  - web/tsconfig.app.json — 화면 소스 타입 검사
  - web/tsconfig.node.json — vite.config.ts 타입 검사
  - web/vite.config.ts — 포트 5174, /api·/dicomweb 프록시, Vitest
  - 지시문서: docs/ai-tasks/w01/W01-01-repo-bootstrap.md
  - 요구사항: 없음 (기반 코드)
-->

# web

Vite + React + TypeScript. 개발 서버는 `http://localhost:5174` 이고 `/api`·`/dicomweb` 은 `http://localhost:8090` 으로 넘긴다.

`package.json`, `tsconfig*.json`, `package-lock.json` 은 도구가 형식을 정하므로 헤더 주석 대신 이 파일에 적는다. 타입 검사는 `npm run typecheck` (`tsc -b`), 화면 시험은 `npm test` (`vitest run`)다.

Cornerstone3D 는 W03-01, three 는 W10-01 에서 설치한다.
