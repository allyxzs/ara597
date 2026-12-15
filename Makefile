.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara597-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara597 demo

grafico:
	./bin/ara597 grafico assets/grafico.svg

serve:
	./bin/ara597 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara597 grafico /tmp/ara597-grafico-check.svg
	diff assets/grafico.svg /tmp/ara597-grafico-check.svg
	./bin/ara597 demo > /dev/null
	./bin/ara597 analisar exemplo/acervo.json > /dev/null
	./bin/ara597 linha-do-tempo exemplo/acervo.json > /dev/null

clean:
	rm -f bin/.ara597-bin
