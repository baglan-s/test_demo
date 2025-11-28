build:
	go build -o bin/kaspi-xml ./cmd

run: build
	./bin/kaspi-xml