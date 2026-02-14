APP_NAME=testtask

.PHONY: run build docker-build docker-run test

init:
	go mod init testtask

run:
	go run cmd/app/main.go

build:
	go build -o bin/app cmd/app/main.go

test:
	go test -race ./...

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run --rm -it --name $(APP_NAME) $(APP_NAME)

golangci:
	golangci-lint run ./...