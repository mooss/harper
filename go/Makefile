.PHONY: bench fmt install lint selftests test update-bagend

bench:
	@python3 scripts/bench.py lex

fmt:
	@go fmt ./...

install:
	@go install ./harp/harp

lint:
	@golangci-lint run ./...\
	  --max-issues-per-linter 0\
	  --max-same-issues 0\
	  --allow-parallel-runners

selftests:
	@./test ../harp/tests/*.lisp

test:
	@go test ./...

update-bagend:
	@go get github.com/mooss/bagend && go mod tidy
