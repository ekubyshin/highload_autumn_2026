.DEFAULT_GOAL := up
.PHONY: up ready down reset test integration lint clickhouse-check clickhouse-analytics
up:
	docker compose up -d --build
	$(MAKE) ready
ready:
	sh scripts/wait-hadoop-init.sh
	@docker compose exec -T namenode timeout -k 5s 30s hdfs dfsadmin -report | grep -Fx 'Live datanodes (3):' || { echo 'HDFS not ready: NameNode did not report three live DataNodes within 30s' >&2; exit 1; }
	docker compose up -d --wait --wait-timeout 180 clickhouse redis
	./scripts/clickhouse-check.sh --ready
down:
	docker compose down
# Destructive by design: explicitly requested reset of this Compose project.
reset:
	docker compose down --volumes
test:
	go test -race ./...
	bash scripts/hadoop-test.sh
integration:
	go test -tags=integration -count=1 ./integration
		sh scripts/wait-hadoop-init-test.sh
		python3 scripts/redis-experiment-test.py
lint:
	golangci-lint run ./...
	golangci-lint run --build-tags=integration ./...
clickhouse-check:
	./scripts/clickhouse-check.sh
clickhouse-analytics:
	./scripts/clickhouse-analytics.sh
include deploy/hadoop/Makefile
include scripts/redis.mk
