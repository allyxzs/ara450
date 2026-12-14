.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara450-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara450 demo

grafico:
	./bin/ara450 grafico assets/grafico.svg

serve:
	./bin/ara450 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara450 grafico /tmp/ara450-grafico-check.svg
	diff assets/grafico.svg /tmp/ara450-grafico-check.svg
	./bin/ara450 demo > /dev/null

clean:
	rm -f bin/.ara450-bin
