.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1408-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1408 demo
grafico:
	./bin/ara1408 grafico assets/grafico.svg
serve:
	./bin/ara1408 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1408 grafico /tmp/ara1408-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1408-grafico-check.svg
	./bin/ara1408 demo > /dev/null
	./bin/ara1408 estimate exemplo/site.json > /dev/null
clean:
	rm -f bin/.ara1408-bin
