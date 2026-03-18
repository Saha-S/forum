.PHONY: build run docker-build docker-run docker-up docker-down clean

# Run locally (requires Go 1.21+ and GCC)
run:
	go mod tidy
	go run ./cmd/main.go

# Build binary locally
build:
	go mod tidy
	CGO_ENABLED=1 go build -o forum ./cmd/main.go

# Docker commands
docker-build:
	docker build -t literary-lions-forum .

docker-run: docker-build
	docker run -d \
		--name literary-lions \
		-p 8080:8080 \
		-v forum-data:/app/data \
		-v forum-uploads:/app/static/uploads \
		literary-lions-forum

docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

# Cleanup
clean:
	rm -f forum
	rm -f *.db *.db-journal *.db-wal *.db-shm
	docker-compose down -v 2>/dev/null || true
	docker rmi literary-lions-forum 2>/dev/null || true
