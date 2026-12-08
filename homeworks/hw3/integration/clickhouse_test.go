//go:build integration

package integration

import (
	"context"
	"crypto/rand"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestClickHouseEvents(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	const initDir = "/docker-entrypoint-initdb.d/"
	var files []tc.ContainerFile
	for _, name := range []string{"01_schema.sql", "02_users.sh", "templates/02_users.sql", "03_seed.sql"} {
		mode := int64(0644)
		if filepath.Ext(name) == ".sh" {
			mode = 0755
		}
		files = append(files, tc.ContainerFile{HostFilePath: filepath.Join("..", "deploy", "clickhouse", "init", name), ContainerFilePath: initDir + name, FileMode: mode})
	}
	password := rand.Text()
	c, err := tc.GenericContainer(ctx, tc.GenericContainerRequest{ContainerRequest: tc.ContainerRequest{
		Image: "clickhouse/clickhouse-server:25.8.12.129", Files: files,
		Env:        map[string]string{"CLICKHOUSE_PASSWORD": rand.Text(), "CLICKHOUSE_ANALYST_PASSWORD": password, "CLICKHOUSE_DEFAULT_ACCESS_MANAGEMENT": "1"},
		WaitingFor: wait.ForExec([]string{"sh", "-c", `grep -q clickhouse /proc/1/comm && clickhouse-client -q 'SELECT 1'`}).WithStartupTimeout(2 * time.Minute),
	}, Started: true})
	if c != nil {
		t.Cleanup(func() {
			if err := tc.TerminateContainer(c); err != nil {
				t.Errorf("terminate ClickHouse: %v", err)
			}
		})
	}
	if err != nil {
		t.Fatal(err)
	}
	code, r, err := c.Exec(ctx, []string{"clickhouse-client", "--user", "analyst_ro", "--password", password, "-q", `SELECT count(), uniqExact(toYYYYMM(event_time)), min(user_id), max(user_id), countIf(event_type IN ('view','click') AND amount != 0) FROM events`}, exec.Multiplexed())
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if code != 0 || strings.TrimSpace(string(b)) != "10000000\t3\t1\t100000\t0" {
		t.Fatalf("analyst SELECT: exit %d: %s", code, b)
	}
}
