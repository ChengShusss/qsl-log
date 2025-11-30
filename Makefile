# Makefile for QSL Log Backend

# Build backend to target directory
build:
	@echo "Building backend..."
	cd back-end && go build -o ../target/qsl-log-backend .

build-front:
	@echo "Building frontend"
	cd front-end && npm run build  && cp -rf dist ../target/

build-cmd:
	@echo "Building command tools"
	cd back-end && go build -o ../target/add-user cmd/add-user/main.go

build-data:
	@echo "Build data dir"
	mkdir -p target/data

# Run backend
run: build build-front build-data
	@echo "Running qsl record"
	cd target && ./qsl-log-backend

# Clean target directory
clean:
	@echo "Cleaning target directory..."
	rm -f target/qsl-log-backend

.PHONY: build run clean

build-image:
	@echo "Build Docker image"
	docker build -t qsl-log:v0.1 .