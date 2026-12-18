.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2088-bin .
test:
	go vet ./...
	go test ./... -count=1 -v
demo:
	./bin/ara2088 demo
grafico:
	./bin/ara2088 grafico assets/grafico.svg
serve:
	./bin/ara2088 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2088 grafico /tmp/ara2088-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2088-grafico-check.svg
	./bin/ara2088 demo > /dev/null
	./bin/ara2088 atlas exemplo/aplicacoes.json > /dev/null
clean:
	rm -f bin/.ara2088-bin
