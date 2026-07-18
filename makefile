run:
	go run ./cmd/main.go

build:
	CGO_ENABLED=0 go build -o ./app cmd/main.go
	
deps:
	go mod download

fmt: 
	go fmt ./...

vet:
	go vet ./...

lint: fmt vet
	golangci-lint run

test:
	go test ./...