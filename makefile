run:
	go run ./cmd/main.go

build:
	CGO_ENABLED=0 go build -o /bin/steamapiwebapp cmd/main.go
	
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

docker-build:
	docker build -t rushdown.docker/rushdownsteamapi:latest .

docker-run:
	docker run -p 8090:8090 rushdown.docker/rushdownsteamapi:latest
