# Docker 常用速查

> 简洁版。结合本项目：用容器跑 MySQL，本机 Go 连 `127.0.0.1:3306`。

---

## 基本概念

| 词 | 意思 |
|----|------|
| 镜像 image | 只读模板，如 `mysql:8.0` |
| 容器 container | 镜像跑起来的实例 |
| 数据卷 volume | 持久化数据，容器删了数据还能在 |
| 端口映射 `-p` | 宿主机端口 → 容器端口 |

```text
镜像 → docker run → 容器（正在跑的服务）
```

---

## 镜像

```bash
docker pull mysql:8.0          # 拉镜像
docker images                  # 本地有哪些镜像
docker rmi mysql:8.0           # 删镜像
```

---

## 容器生命周期

```bash
docker run ...                 # 创建并启动
docker ps                      # 看正在跑的
docker ps -a                   # 含已停止的
docker stop book-mysql         # 停止
docker start book-mysql        # 启动已有容器
docker restart book-mysql      # 重启
docker rm book-mysql           # 删容器（先 stop；或 rm -f 强制）
docker rename old new          # 改名
```

---

## 本项目：起 MySQL（不用 compose）

```bash
docker run -d \
  --name book-mysql \
  -e MYSQL_ROOT_PASSWORD=root123 \
  -e MYSQL_DATABASE=book \
  -p 3306:3306 \
  -v book-mysql-data:/var/lib/mysql \
  mysql:8.0
```

| 参数 | 意思 |
|------|------|
| `-d` | 后台运行 |
| `--name` | 容器名 |
| `-e` | 环境变量 |
| `-p 3306:3306` | 宿主机:容器 |
| `-v 名:路径` | 挂数据卷 |
| 最后的镜像名 | 用哪个镜像 |

---

## 进容器 / 看日志

```bash
docker logs book-mysql                 # 日志
docker logs -f book-mysql              # 跟踪日志
docker exec -it book-mysql bash        # 进容器 shell
docker exec -it book-mysql mysql -uroot -proot123   # 直接进 mysql
```

| 命令 | 意思 |
|------|------|
| `logs` | 看容器输出 |
| `exec` | 在已运行容器里再跑一条命令 |
| `-it` | 交互终端 |

---

## 数据卷

```bash
docker volume ls                       # 列表
docker volume inspect book-mysql-data  # 详情
docker volume rm book-mysql-data       # 删除（数据没）
```

---

## 网络 / 端口（知道即可）

```bash
docker port book-mysql                 # 端口映射
docker network ls                      # 网络列表
```

本机访问容器服务：用 `127.0.0.1` + 你映射的宿主机端口。

---

## 清理

```bash
docker stop book-mysql && docker rm book-mysql   # 删指定容器
docker image prune                               # 清无用镜像
docker volume prune                              # 清无用卷（小心）
docker system prune                              # 大扫除（小心）
```

---

## 和 compose 的区别（先不用也行）

| 方式 | 特点 |
|------|------|
| `docker run` | 一条条命令起容器，本阶段够用 |
| `docker compose up` | 用 yml 一次起多个服务 |

先会 `run / ps / logs / exec / stop / start` 即可。

---

## 最短记忆

```text
pull  → 下载镜像
run   → 跑起来
ps    → 看看在不在
logs  → 出问题先看日志
exec  → 进容器干活
stop/start → 关/开
rm    → 删容器
```
