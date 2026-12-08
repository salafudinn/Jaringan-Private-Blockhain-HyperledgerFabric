.PHONY: frontend-install frontend-build build build-linux test vet run

frontend-install:
	cd frontend && npm install

frontend-build:
	cd frontend && npm run build

build: frontend-build
	go build -o bin/supplychain-webapp ./cmd/server

build-linux: frontend-build
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/supplychain-webapp-linux-amd64 ./cmd/server

vet:
	go vet ./...

test:
	go test -v -cover ./...

run:
	go run ./cmd/server
