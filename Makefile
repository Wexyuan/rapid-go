.PHONY: wire run build clean migrate help

help:
	@echo "Available commands:"
	@echo "  migrate - Run database migration"
	@echo "  wire    - Generate wire dependencies"
	@echo "  run     - Run application"
	@echo "  build   - Build application"
	@echo "  clean   - Clean build files"

# 运行数据库迁移
migrate:
	@echo "Running database migration..."
	go run ./cmd/server/migration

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