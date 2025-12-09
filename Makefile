.PHONY: wire run build clean help

help:
	@echo "Available commands:"
	@echo "  wire  - Generate wire dependencies"
	@echo "  run   - Run the application"
	@echo "  build - Build the application"
	@echo "  clean - Clean build files"

# 生成wire依赖
wire:
	@echo "Generating wire dependencies..."
	go generate ./cmd/server/wire

# 启动应用
run: wire
	@echo "Starting application..."
	go run ./cmd/server

# 构建应用
build: wire
	@echo "Building application..."
	go build -o bin/server ./cmd/server

# 清理构建文件
clean:
	@echo "Cleaning build files..."
	rm -rf bin/
	rm -f cmd/server/wire/wire_gen.go