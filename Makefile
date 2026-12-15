.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara816-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara816 demo

grafico:
	./bin/ara816 grafico assets/grafico.svg

serve:
	./bin/ara816 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara816 grafico /tmp/ara816-grafico-check.svg
	diff assets/grafico.svg /tmp/ara816-grafico-check.svg
	./bin/ara816 demo > /dev/null

clean:
	rm -f bin/.ara816-bin
