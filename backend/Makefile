# FriendBook AI 常用命令
.PHONY: build run test swag clean docker-up docker-down docker-logs

# 编译二进制到 bin/
build:
	go build -o bin/server cmd/server/main.go

# 本地运行
run:
	go run cmd/server/main.go

# 运行全部测试（详细信息 + 覆盖率）
test:
	go test ./... -v -cover

# 生成 Swagger 文档（需先 go install github.com/swaggo/swag/cmd/swag@latest）
swag:
	swag init -g cmd/server/main.go -o docs

# 清理构建产物
clean:
	rm -rf bin/ logs/

# 按 Dockerfile 构建 app 镜像，并后台启动 compose 里的全部服务（app / mysql / redis）
# --build：启动前先构建；-d：放到后台
docker-up:
	docker-compose up -d --build

# 停掉并删除本次 compose 创建的容器和网络。数据卷 mysql_data / redis_data 还在
docker-down:
	docker-compose down

# 持续看 app 容器的日志。Ctrl+C 只退出查看，不会停容器
docker-logs:
	docker-compose logs -f app
