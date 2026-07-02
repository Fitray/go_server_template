include .env
export
export PROJECT_ROOT=$(shell pwd)

run: .env
	@go run $(PROJECT_ROOT)/cmd/app/main.go