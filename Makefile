start-db:
	bash bin/database/start.sh

stop-db:
	bash bin/database/stop.sh

start:
	SERVER_ADDRESS=":8082" \
	DATABASE_DSN="host=localhost port=5433 user=postgres password=postgres dbname=gcpfaqs-svc-accesss_test sslmode=disable" \
	bash bin/app/start.sh

tests:
	POSTGRES_TEST_DSN="host=localhost port=5433 user=postgres password=postgres dbname=gcpfaqs-svc-accesss_test sslmode=disable" \
	bash bin/app/tests.sh