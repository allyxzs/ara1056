.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1056-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1056 demo
grafico:
	./bin/ara1056 grafico assets/grafico.svg
serve:
	./bin/ara1056 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1056 grafico /tmp/ara1056-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1056-grafico-check.svg
	./bin/ara1056 demo > /dev/null
	./bin/ara1056 check exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara1056-bin
