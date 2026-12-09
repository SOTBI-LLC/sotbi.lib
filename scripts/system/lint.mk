.PHONY: lint
lint:
	golangci-lint run $(if $(filter 1,$(CHECK_ONLY)),--fix=false,--fix) --timeout 120s ./...

