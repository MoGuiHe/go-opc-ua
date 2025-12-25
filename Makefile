#!/bin/bash
# Makefile for OPC UA Server

.PHONY: help build run test clean docker-build docker-run docker-compose-up docker-compose-down setup dev-setup

help:
	@echo "OPC UA Server - Available Commands"
	@echo "==================================="
	@echo "make setup           - Setup project (download deps)"
	@echo "make build           - Build binary"
	@echo "make run             - Run server"
	@echo "make test            - Run tests"
	@echo "make clean           - Clean artifacts"
	@echo "make docker-build    - Build Docker image"
	@echo "make docker-run      - Run Docker container"
	@echo "make docker-compose-up   - Start with docker-compose"
	@echo "make docker-compose-down - Stop docker-compose"

setup:
	@echo "Setting up project..."
	go mod download
	mkdir -p bin logs data

build: setup
	@echo "Building server..."
	CGO_ENABLED=0 go build -v -o bin/opcua-server cmd/main.go
	@echo "✓ Build completed: ./bin/opcua-server"

run: build
	@echo "Running server..."
	./bin/opcua-server

test:
	@echo "Running tests..."
	go test -v ./...

clean:
	@echo "Cleaning artifacts..."
	rm -rf bin/ logs/* data/*
	@echo "✓ Cleanup completed"

docker-build:
	@echo "Building Docker image..."
	docker build -t opcua-server:latest .
	@echo "✓ Docker image built"

docker-run: docker-build
	@echo "Running Docker container..."
	docker run -d \
		--name opcua-server \
		-p 4840:4840 \
		-p 50001:50001 \
		-v $$(pwd)/logs:/root/logs \
		opcua-server:latest
	@echo "✓ Container started. Check with: docker logs opcua-server"

docker-compose-up:
	@echo "Starting with docker-compose..."
	docker-compose up -d
	@echo "✓ Services started"
	docker-compose logs -f

docker-compose-down:
	@echo "Stopping docker-compose..."
	docker-compose down
	@echo "✓ Services stopped"

lint:
	@echo "Running linter..."
	go vet ./...
	golangci-lint run ./... || echo "Install golangci-lint to run full linting"

fmt:
	@echo "Formatting code..."
	go fmt ./...

deps:
	@echo "Current dependencies:"
	go list -m all
