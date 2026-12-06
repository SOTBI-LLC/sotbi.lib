ifneq ($(CHECK_ONLY),1)
LINT_FIX := --fix
endif

.PHONY: lint
lint:
	golangci-lint run $(LINT_FIX) --timeout 120s ./...

