TEST?=$$(go list ./...)

default: build

build: fmtcheck
	go install

fmt:
	@echo "==> Fixing source code with gofmt..."
	gofmt -w -s .

# Currently required by tf-deploy compile
fmtcheck:
	@echo "==> Checking source code against gofmt..."
	@sh -c "'$(CURDIR)/scripts/gofmtcheck.sh'"

generate: build
	go generate ./...
	go run ./scripts/strip-doc-headers.go ./docs

lint:
	@echo "==> Checking source code against linters..."
	@golangci-lint run ./...

test: fmtcheck
	go test -race -count=1 $(TESTARGS) -timeout=60s $(TEST)
