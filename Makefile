SHELL := c:\Windows\System32\WindowsPowerShell\
# include .env

.PHONY: $(wildcard *)

# @sed -n 's/^##//p' Makefile column -t -s ':' | sed -e 's/^//'
help:
	@echo "Usage:"
	@powershell "select-string  -pattern '^\## ' Makefile | Select-Object -ExpandProperty Line"

## docs: open local site to view documentation
docs:
	@go tool pkgsite -open

## watch: watch for changes
watch:
	@go tool air -c .air.toml

## build: build app
build:
	@go build -o .\bin\main.exe .\cmd\todo\main.go

## run: run app, build first
run: gen-templ build
	@.\bin\main.exe

## test: run tests
test:
	@go tool templ generate
	@echo "Testing..."
	@go tool gotestsum --format testname ./...

## cover: run coverage report
cover:
	go test -cover ./...

## test-watch: run test
test-watch:
	@go tool air -c .air_test.toml

##	@go test -v .\...

## lint: run linters
lint:
	@golangci-lint run

## gen-templ:
gen-templ:
	@go tool templ generate

## all: build and test
all: build test
