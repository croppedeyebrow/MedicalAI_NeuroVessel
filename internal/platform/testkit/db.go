// 파일: internal/platform/testkit/db.go
// 목적: 시험마다 깨끗한 PostgreSQL 을 주어 시험이 서로 간섭하지 않게 한다.
// 기능:
//   - NewDB: 마이그레이션이 적용된 데이터베이스의 연결 풀
//   - NewEmptyDB: 빈 데이터베이스 주소 (마이그레이션 시험)
//   - Shutdown: 이 패키지가 띄운 컨테이너 종료
// 연관:
//   - internal/platform/testkit/doc.go — 패키지 설명
//   - db/migrations.go — 템플릿에 Up
//   - db/migrations_test.go — NewEmptyDB·NewDB
//   - internal/platform/bus/publish_test.go — NewDB
//   - internal/app/system_handlers_test.go — NewDB
//   - deploy/compose.dev.yml — 같은 postgres:16
//   - docs/ai-tasks/00-공통규칙.md — 시험은 실제 PostgreSQL, 목 DB 금지
//   - 지시문서: docs/ai-tasks/w01/W01-02-system-status.md
//   - 요구사항: 없음 (기반 코드)

package testkit

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	dbmigrations "github.com/croppedeyebrow/MedicalAI_NeuroVessel/db"
)

// EnvRyukDisabled 는 testcontainers 정리 컨테이너를 끄는 환경변수다.
// 윈도우에는 유닉스 소켓이 없어 Ryuk 이 바로 죽으므로, 소켓이 없으면 끄고 Shutdown 으로 정리한다.
const EnvRyukDisabled = "TESTCONTAINERS_RYUK_DISABLED"

const dockerSocketPath = "/var/run/docker.sock"

// EnvTestDBURL 이 있으면 컨테이너 대신 그 서버를 쓴다.
const EnvTestDBURL = "NV_TEST_DB_URL"

const (
	postgresImage = "postgres:16"
	templateDB    = "nv_template"
	adminDB       = "postgres"
	dbUser        = "nv"
	dbPassword    = "nv"
)

var (
	serverOnce      sync.Once
	serverURL       string
	serverErr       error
	serverContainer *postgres.PostgresContainer

	templateOnce sync.Once
	templateErr  error

	dbCounter atomic.Int64
)

func disableRyukWithoutUnixSocket() error {
	if envOrEmpty(EnvRyukDisabled) != "" {
		return nil
	}
	if _, err := os.Stat(dockerSocketPath); err == nil {
		return nil
	}
	if err := os.Setenv(EnvRyukDisabled, "true"); err != nil {
		return fmt.Errorf("%s 를 설정할 수 없다: %w", EnvRyukDisabled, err)
	}
	return nil
}

// Shutdown 은 이 패키지가 띄운 PostgreSQL 컨테이너를 종료한다.
// 호출: 각 시험 패키지의 TestMain. NV_TEST_DB_URL 을 썼으면 아무것도 하지 않는다.
func Shutdown() {
	if serverContainer == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	_ = serverContainer.Terminate(ctx)
	serverContainer = nil
}

// NewDB 는 마이그레이션이 적용된 새 데이터베이스의 연결 풀을 돌려준다.
// 호출: 통합 시험. 시험이 끝나면 풀을 닫고 데이터베이스를 지운다.
func NewDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	admin := adminConnectionString(t)
	ensureTemplate(t, admin)

	name := uniqueDBName("test")
	execOnAdmin(t, admin, fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", quoteIdent(name), quoteIdent(templateDB)))
	t.Cleanup(func() { dropDatabase(admin, name) })

	pool, err := pgxpool.New(context.Background(), withDatabase(t, admin, name))
	if err != nil {
		t.Fatalf("시험 DB 연결 풀을 만들 수 없다: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// NewEmptyDB 는 스키마가 없는 새 데이터베이스 주소를 돌려준다.
// 호출: db/migrations_test.go.
func NewEmptyDB(t *testing.T) string {
	t.Helper()
	admin := adminConnectionString(t)
	name := uniqueDBName("empty")
	execOnAdmin(t, admin, fmt.Sprintf("CREATE DATABASE %s", quoteIdent(name)))
	t.Cleanup(func() { dropDatabase(admin, name) })
	return withDatabase(t, admin, name)
}

func adminConnectionString(t *testing.T) string {
	t.Helper()
	serverOnce.Do(func() {
		if fromEnv := envOrEmpty(EnvTestDBURL); fromEnv != "" {
			serverURL = fromEnv
			return
		}
		if err := disableRyukWithoutUnixSocket(); err != nil {
			serverErr = err
			return
		}
		ctx := context.Background()
		container, err := postgres.Run(ctx, postgresImage,
			postgres.WithDatabase(adminDB),
			postgres.WithUsername(dbUser),
			postgres.WithPassword(dbPassword),
			postgres.BasicWaitStrategies(),
		)
		if err != nil {
			serverErr = fmt.Errorf("PostgreSQL 컨테이너를 띄울 수 없다 (Docker 가 떠 있는지 확인): %w", err)
			return
		}
		serverContainer = container
		serverURL, serverErr = container.ConnectionString(ctx, "sslmode=disable")
	})
	if serverErr != nil {
		t.Fatalf("%v", serverErr)
	}
	return withDatabase(t, serverURL, adminDB)
}

func ensureTemplate(t *testing.T, admin string) {
	t.Helper()
	templateOnce.Do(func() {
		_, _ = execOnAdminErr(admin, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", quoteIdent(templateDB)))
		if _, err := execOnAdminErr(admin, fmt.Sprintf("CREATE DATABASE %s", quoteIdent(templateDB))); err != nil {
			templateErr = fmt.Errorf("템플릿 데이터베이스를 만들 수 없다: %w", err)
			return
		}
		if err := dbmigrations.Up(withDatabaseURL(admin, templateDB)); err != nil {
			templateErr = fmt.Errorf("템플릿에 마이그레이션을 적용할 수 없다: %w", err)
		}
	})
	if templateErr != nil {
		t.Fatalf("%v", templateErr)
	}
}

func uniqueDBName(prefix string) string {
	return fmt.Sprintf("nv_%s_%d_%d", prefix, time.Now().UnixNano()%1_000_000, dbCounter.Add(1))
}

func withDatabase(t *testing.T, base, name string) string {
	t.Helper()
	changed, err := url.Parse(base)
	if err != nil {
		t.Fatalf("DB 주소를 해석할 수 없다: %v", err)
	}
	changed.Path = "/" + name
	return changed.String()
}

func withDatabaseURL(base, name string) string {
	changed, err := url.Parse(base)
	if err != nil {
		return base
	}
	changed.Path = "/" + name
	return changed.String()
}

func execOnAdmin(t *testing.T, admin, statement string) {
	t.Helper()
	if _, err := execOnAdminErr(admin, statement); err != nil {
		t.Fatalf("관리 명령 실패 (%s): %v", statement, err)
	}
}

func execOnAdminErr(admin, statement string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, admin)
	if err != nil {
		return "", err
	}
	defer func() { _ = conn.Close(ctx) }()
	_, err = conn.Exec(ctx, statement)
	return statement, err
}

func dropDatabase(admin, name string) {
	_, _ = execOnAdminErr(admin, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", quoteIdent(name)))
}

func envOrEmpty(key string) string {
	return os.Getenv(key)
}

// quoteIdent 는 시험이 만든 데이터베이스 이름을 큰따옴표로 감싼다. 이름에 따옴표는 없다.
func quoteIdent(name string) string {
	return `"` + name + `"`
}
