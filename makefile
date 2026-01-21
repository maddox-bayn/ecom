build:
	go build -o main cmd/api/main.go

test:
	go test -v ./...

run:
	go run cmd/api/main.go