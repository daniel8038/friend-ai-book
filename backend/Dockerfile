# 阶段 1：只用来编译，这个镜像不会拿去跑服务
FROM golang:1.27-alpine AS builder
# 没有 /app 就创建，后面的命令都在这个目录执行
WORKDIR /app
# 先只拷依赖清单。go.mod / go.sum 没变时，下一行下载结果可以复用缓存 比如只改写main.go 这里是不会再次下载的
COPY go.mod go.sum ./
RUN go mod download

# 再拷源码
COPY . .
# 和本机 go build 相同，多三个给容器用的约束：
#   CGO_ENABLED=0     静态编译，运行阶段的小系统没有 C 库也能跑
#   GOOS=linux        产物必须是 Linux 程序（Mac 上直接编出来的是 Mac 程序）
#   -ldflags="-w -s"  去掉调试信息，二进制更小，可去掉
#   -o server         输出到 /app/server
#   cmd/server/main.go  入口，和 Makefile 里同一个 main
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server cmd/server/main.go

# 阶段 2：真正拿去跑的镜像。里面没有 Go，只有一个小 Linux
# alpine:3.20 是运行用的基础系统；AS runtime 只是给本阶段起名
FROM alpine:3.20 AS runtime
# 程序用相对路径读 configs/config.yaml，所以当前目录必须是 /app
WORKDIR /app
# 从阶段 1 的 /app/server 把编译好的二进制拷到这里，变成 /app/server
COPY --from=builder /app/server .
# 从本机（构建上下文）拷配置。main 读的是 configs/config.yaml，所以要保持这层目录
COPY configs/config.yaml ./configs/config.yaml
# 声明容器监听 8080。真正映射到本机端口靠 compose 的 ports
EXPOSE 8080
# 容器启动时执行的命令，相当于在 /app 里运行 ./server
CMD ["./server"]