DAY_DIR = $(shell printf 'day%02d' $$(expr $(DAY) + 0))

.PHONY: new run test check-day

new: check-day
	@./scripts/newday.sh $(DAY)

run: check-day
	@go run ./$(DAY_DIR) $(INPUT)

test: check-day
	@go test ./$(DAY_DIR) -v

check-day:
	@if [ -z "$(DAY)" ]; then echo "usage: make <new|run|test> DAY=1 [INPUT=path]"; exit 1; fi
