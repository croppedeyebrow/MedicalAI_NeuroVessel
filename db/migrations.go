// 파일: db/migrations.go
// 목적: 마이그레이션 SQL 을 실행 파일에 넣어 어디서나 같은 스키마를 적용하게 한다.
// 기능:
//   - FS: db/migrations/*.sql embed
//   - Up, Down, Version: 적용·되돌리기·현재 버전
// 연관:
//   - db/doc.go — 패키지 설명
//   - db/migrations/0001_platform.up.sql — 스키마
//   - db/migrations/0001_platform.down.sql — 되돌리기
//   - db/migrations_test.go — up → down → up, 감사 추가 전용
//   - cmd/neurovessel/migrate.go — migrate 하위 명령
//   - internal/platform/testkit/db.go — 시험 템플릿에 적용
//   - worker/tests/conftest.py — 템플릿 DB 에 migrate up --db
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: REQ-AUD-001(골격) / HAZ-11 / TST-SYS-001~003

package db

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	pgxmigrate "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	// pgx 의 database/sql 드라이버. golang-migrate 가 *sql.DB 를 받는다.
	_ "github.com/jackc/pgx/v5/stdlib"
)

// FS 는 db/migrations 아래 SQL 을 담은 embed 파일 시스템이다.
//
//go:embed migrations/*.sql
var FS embed.FS

// Up 은 아직 적용되지 않은 마이그레이션을 모두 적용한다.
// 호출: cmd/neurovessel/migrate.go, internal/platform/testkit, worker 시험의 템플릿 DB.
// 적용할 것이 없으면 nil 이다.
func Up(dbURL string) error {
	return withMigrate(dbURL, func(m *migrate.Migrate) error { return m.Up() })
}

// Down 은 적용된 마이그레이션을 모두 되돌린다.
// 호출: cmd/neurovessel/migrate.go, db/migrations_test.go. 되돌릴 것이 없으면 nil 이다.
func Down(dbURL string) error {
	return withMigrate(dbURL, func(m *migrate.Migrate) error { return m.Down() })
}

// Version 은 적용된 마이그레이션 번호와 dirty 여부를 돌려준다.
// 아무것도 적용되지 않았으면 (0, false, nil) 이다.
func Version(dbURL string) (version uint, dirty bool, err error) {
	err = withMigrate(dbURL, func(m *migrate.Migrate) error {
		v, d, vErr := m.Version()
		if errors.Is(vErr, migrate.ErrNilVersion) {
			version, dirty = 0, false
			return nil
		}
		version, dirty = v, d
		return vErr
	})
	return version, dirty, err
}

// withMigrate 는 핸들을 열어 fn 에 넘기고 닫는다.
// migrate.ErrNoChange 는 할 일이 없었다는 뜻이므로 오류로 보지 않는다.
func withMigrate(dbURL string, fn func(*migrate.Migrate) error) error {
	source, err := iofs.New(FS, "migrations")
	if err != nil {
		return fmt.Errorf("마이그레이션 파일을 읽을 수 없다: %w", err)
	}

	sqlDB, err := sql.Open("pgx/v5", dbURL)
	if err != nil {
		return fmt.Errorf("DB 연결을 열 수 없다: %w", err)
	}

	driver, err := pgxmigrate.WithInstance(sqlDB, &pgxmigrate.Config{})
	if err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("마이그레이션 드라이버를 만들 수 없다: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		_ = sqlDB.Close()
		return fmt.Errorf("마이그레이션을 준비할 수 없다: %w", err)
	}

	runErr := fn(m)
	if errors.Is(runErr, migrate.ErrNoChange) {
		runErr = nil
	}

	sourceErr, dbErr := m.Close()
	return errors.Join(runErr, sourceErr, dbErr)
}
