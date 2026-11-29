#!/bin/bash

cd "$(dirname "$0")/../.." || exit 1

POSTGRES_TEST_DSN="host=localhost port=5433 user=postgres password=postgres dbname=gcpfaqs-svc-accesss_test sslmode=disable" \
	go test -count=1 ./...
