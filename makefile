build:
	go build -o main cmd/main.go

test:
	go test -v ./...

run:
	go run cmd/main.go