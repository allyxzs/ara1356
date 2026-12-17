.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1356-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1356 demo
grafico:
	./bin/ara1356 grafico assets/grafico.svg
serve:
	./bin/ara1356 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1356 grafico /tmp/ara1356-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1356-grafico-check.svg
	./bin/ara1356 demo > /dev/null
	./bin/ara1356 route exemplo/roteiro.json > /dev/null
clean:
	rm -f bin/.ara1356-bin
