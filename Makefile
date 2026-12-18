.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1932-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1932 demo
grafico:
	./bin/ara1932 grafico assets/grafico.svg
serve:
	./bin/ara1932 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1932 grafico /tmp/ara1932-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1932-grafico-check.svg
	./bin/ara1932 demo > /dev/null
	./bin/ara1932 jam exemplo/geleia.json > /dev/null
clean:
	rm -f bin/.ara1932-bin
