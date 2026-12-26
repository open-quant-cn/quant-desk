#!/bin/sh
set -eu

cd "$(dirname "$0")/.."

compose() {
	docker compose -f docker-compose-test.yml -p quant-desk-test "$@"
}

cleanup() {
	status=$?
	trap - EXIT INT TERM
	compose down -v
	exit "$status"
}

cleanup_after_test=false
test_mode=""

while [ "$#" -gt 0 ]; do
	case "$1" in
	--cleanup)
		cleanup_after_test=true
		;;
	--cover | --verbose)
		if [ -n "$test_mode" ]; then
			echo "usage: sh scripts/test.sh [--cover|--verbose] [--cleanup]" >&2
			exit 2
		fi
		test_mode="$1"
		;;
	*)
		echo "usage: sh scripts/test.sh [--cover|--verbose] [--cleanup]" >&2
		exit 2
		;;
	esac
	shift
done

if [ "$cleanup_after_test" = true ]; then
	trap cleanup EXIT INT TERM
fi

compose up -d --wait

case "$test_mode" in
"")
	set -- -count=1 ./...
	;;
--cover)
	set -- -count=1 -v -cover ./...
	;;
--verbose)
	set -- -count=1 -v ./...
	;;
esac

TEST_DB_DSN="${TEST_DB_DSN:-mysql://root:root@tcp(127.0.0.1:3307)/test_db?parseTime=true}" \
TEST_MIGRATION_DIR="${TEST_MIGRATION_DIR:-$PWD/common/dbs/dbtest/migrations}" \
TEST_REDIS_URL="${TEST_REDIS_URL:-redis://127.0.0.1:6379/0}" \
	go test "$@"
