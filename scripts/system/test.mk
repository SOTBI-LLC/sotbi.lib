.PHONY: test test-ci
test: fullfmt
	bash -c 'set -a; . .env; set +a; go test  ./... -v --race --tags=tests'

test-cov:  ## Запустить тесты с покрытием
	go test --tags=tests -coverpkg=./internal/... -coverprofile=coverage.txt ./...
	go tool cover -func coverage.txt
	rm coverage.txt

test-ci:
	bash -c 'set -a; if [ -f .env ]; then . ./.env; fi; set +a; exec go test --tags=tests -v --race -coverpkg=./pkg/... ./... -json' > test-results.json
