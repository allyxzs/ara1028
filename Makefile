.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara1028-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara1028 demo

grafico:
	./bin/ara1028 grafico assets/grafico.svg

serve:
	./bin/ara1028 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara1028 grafico /tmp/grafico-1028.svg
	diff assets/grafico.svg /tmp/grafico-1028.svg
	./bin/ara1028 demo > /dev/null
	./bin/ara1028 avaliar exemplo/parcela-exemplo.json > /dev/null

clean:
	rm -f bin/.ara1028-bin
