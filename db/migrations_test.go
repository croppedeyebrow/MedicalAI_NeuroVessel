// 파일: db/migrations_test.go
// 목적: 마이그레이션이 올라갔다 내려갔다 다시 올라가고, 감사 기록은 고치거나 지울 수 없음을 증명한다.
// 기능:
//   - TestMigrate_UpDownUp
//   - TestAuditEntry_AppendOnly
//   - TestMain: 시험 컨테이너 정리
// 연관:
//   - db/migrations.go — Up·Down·Version
//   - db/migrations/0001_platform.up.sql — forbid_mutation, audit_entry
//   - db/migrations/0001_platform.down.sql — 되돌리기
//   - internal/platform/testkit/db.go — NewEmptyDB·NewDB
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: REQ-AUD-001(골격) / HAZ-11 / TST-SYS-001

package db_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/db"
	"github.com/croppedeyebrow/MedicalAI_NeuroVessel/internal/platform/testkit"
)

func TestMain(m *testing.M) {
	code := m.Run()
	testkit.Shutdown()
	os.Exit(code)
}

func TestMigrate_UpDownUp(t *testing.T) {
	url := testkit.NewEmptyDB(t)
	if err := db.Up(url); err != nil {
		t.Fatal(err)
	}
	version, dirty, err := db.Version(url)
	if err != nil {
		t.Fatal(err)
	}
	if version != 1 || dirty {
		t.Fatalf("up 뒤 version=%d dirty=%t", version, dirty)
	}
	if !tableExists(t, url, "audit_entry") {
		t.Fatal("up 뒤 audit_entry 가 없다")
	}

	if err := db.Down(url); err != nil {
		t.Fatal(err)
	}
	version, dirty, err = db.Version(url)
	if err != nil {
		t.Fatal(err)
	}
	if version != 0 || dirty {
		t.Fatalf("down 뒤 version=%d dirty=%t", version, dirty)
	}
	if tableExists(t, url, "audit_entry") {
		t.Fatal("down 뒤 audit_entry 가 남아 있다")
	}

	if err := db.Up(url); err != nil {
		t.Fatal(err)
	}
	version, _, err = db.Version(url)
	if err != nil {
		t.Fatal(err)
	}
	if version != 1 {
		t.Fatalf("다시 up 뒤 version=%d", version)
	}
}

func TestAuditEntry_AppendOnly(t *testing.T) {
	pool := testkit.NewDB(t)
	ctx := context.Background()
	_, err := pool.Exec(ctx, `
		INSERT INTO audit_entry (at, actor, request_id, action, entity_type, entity_id, after)
		VALUES ($1, 'actor', 'req', 'create', 'none', '1', '{}'::jsonb)`,
		time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = pool.Exec(ctx, `UPDATE audit_entry SET actor = 'other'`)
	if !isRestrict(err) {
		t.Fatalf("UPDATE 가 막히지 않았다: %v", err)
	}
	_, err = pool.Exec(ctx, `DELETE FROM audit_entry`)
	if !isRestrict(err) {
		t.Fatalf("DELETE 가 막히지 않았다: %v", err)
	}
}

func tableExists(t *testing.T, dbURL, name string) bool {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	var table *string
	if err := conn.QueryRow(ctx, `SELECT to_regclass($1)::text`, "public."+name).Scan(&table); err != nil {
		t.Fatal(err)
	}
	return table != nil
}

func isRestrict(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23001"
}
