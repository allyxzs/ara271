.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara271-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara271 demo

grafico:
	./bin/ara271 grafico assets/grafico.svg

serve:
	./bin/ara271 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara271 grafico /tmp/ara271-grafico-check.svg
	diff assets/grafico.svg /tmp/ara271-grafico-check.svg
	./bin/ara271 demo > /dev/null
	./bin/ara271 analisar exemplo/pulso.json > /dev/null

clean:
	rm -f bin/.ara271-bin
