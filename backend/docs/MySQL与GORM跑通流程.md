# MySQL（Docker）+ GORM 跑通流程

> 目标：先让数据库在 Docker 里跑起来，再用 GORM 连上。  
> **本篇不用 `docker-compose.yml`**，只用 `docker run`。

---

## 0. 你要先搞清的关系

```
Mac 上的 Go 程序 (GORM)
        ↓ 连 127.0.0.1:3306
Docker 容器里的 MySQL
```

- Docker 负责「把 MySQL 装起来并跑着」
- GORM 负责「用 Go 增删改查」
- 看数据：可以用 Docker 进容器敲 SQL，也可以用 Mac 上的图形工具

---

## 1. 前置检查

```bash
docker -v          # 有输出说明 Docker 已装
docker info        # 能通说明 Docker Desktop 已启动
```

没装就先装 [Docker Desktop for Mac](https://www.docker.com/products/docker-desktop/)。

---

## 2. 用 Docker 启动 MySQL（不用 compose）

在任意目录执行：

```bash
docker run -d \
  --name book-mysql \
  -e MYSQL_ROOT_PASSWORD=root123 \
  -e MYSQL_DATABASE=book \
  -p 3306:3306 \
  -v book-mysql-data:/var/lib/mysql \
  mysql:8.0
```

含义（一眼看懂）：

| 参数 | 意思 |
|------|------|
| `-d` | 后台跑 |
| `--name book-mysql` | 容器名，后面命令都用它 |
| `MYSQL_ROOT_PASSWORD` | root 密码 |
| `MYSQL_DATABASE=book` | 自动建好库 `book` |
| `-p 3306:3306` | 宿主机 3306 → 容器 3306 |
| `-v book-mysql-data:...` | 数据卷，容器删了数据还在 |
| `mysql:8.0` | 镜像 |

等十几秒再检查：

```bash
docker ps                         # 状态应是 Up
docker logs book-mysql            # 看到 ready for connections 就好了
```

常用容器命令：

```bash
docker stop book-mysql            # 停
docker start book-mysql           # 再开
docker restart book-mysql         # 重启
docker rm -f book-mysql           # 删容器（数据卷还在，库数据一般还在）
```

---

## 3. 数据库起来了，怎么看数据？（Mac）

### 方式 A：进 Docker 里敲 mysql（推荐先学会）

```bash
docker exec -it book-mysql mysql -uroot -proot123
```

进去后：

```sql
SHOW DATABASES;
USE book;
SHOW TABLES;
SELECT * FROM users;   -- 有表之后再查
EXIT;
```

一条命令直接查（不进入交互）：

```bash
docker exec -it book-mysql mysql -uroot -proot123 -e "SHOW DATABASES;"
```

> 是的：在 Mac 上你经常是 **对 Docker 容器执行命令**，再在里面用 `mysql` 客户端。

### 方式 B：Mac 图形工具（更直观）

随便选一个：

- [TablePlus](https://tableplus.com/)（常用）
- Sequel Ace
- DBeaver

连接信息填：

| 项 | 值 |
|----|----|
| Host | `127.0.0.1` |
| Port | `3306` |
| User | `root` |
| Password | `root123` |
| Database | `book` |

连上就能点表看数据，不用背太多 SQL。

### 方式 C：本机安装 mysql 客户端（可选）

```bash
brew install mysql-client
mysql -h127.0.0.1 -P3306 -uroot -proot123
```

本质还是连 Docker 映射出来的端口，只是客户端装在 Mac 上。

---

## 4. 在项目配置里写上 MySQL

编辑 `configs/config.yaml`，加上（示例）：

```yaml
mysql:
  host: 127.0.0.1      # 注意：本机连 Docker 用 127.0.0.1，不是 mysql
  port: 3306
  username: root
  password: root123
  database: book
  charset: utf8mb4
  max_idle_conns: 10
  max_open_conns: 100
  log_level: info
```

对应 `internal/config` 里要有 `MySQLConfig` + `DSN()`（参考 FriendBook-AI-main）。

DSN 长这样：

```text
root:root123@tcp(127.0.0.1:3306)/book?charset=utf8mb4&parseTime=True&loc=Local
```

---

## 5. 用 GORM 连上（最小步骤）

### 5.1 装依赖（在 `backend` 目录）

```bash
cd backend
go get gorm.io/gorm
go get gorm.io/driver/mysql
```

### 5.2 建一个 model（示例）

`internal/model/user.go`：

```go
package model

type User struct {
    ID       uint   `gorm:"primaryKey" json:"id"`
    Username string `gorm:"size:64;uniqueIndex;not null" json:"username"`
    Password string `gorm:"size:128;not null" json:"-"`
}
```

### 5.3 初始化 DB + AutoMigrate

思路（放 `internal/initialize/db.go`）：

1. `gorm.Open(mysql.Open(cfg.DSN()), &gorm.Config{})`
2. `db.AutoMigrate(&model.User{})` —— 自动建/改表
3. 在 `main` 里调用 `InitDB`

成功后去看表：

```bash
docker exec -it book-mysql mysql -uroot -proot123 -e "USE book; SHOW TABLES; DESC users;"
```

### 5.4 先做一次增删改查验证

```go
// 增
db.Create(&model.User{Username: "tom", Password: "xxx"})

// 查
var u model.User
db.Where("username = ?", "tom").First(&u)

// 改
db.Model(&u).Update("password", "yyy")

// 删
db.Delete(&u)
```

再用 Docker / TablePlus 看 `users` 表，确认数据变了，就算跑通。

---

## 6. 推荐学习顺序（先跑起来）

1. `docker run` 起 MySQL  
2. `docker exec ... mysql` 能进去、`SHOW DATABASES`  
3. 配置 yaml + DSN  
4. GORM `Open` 成功  
5. `AutoMigrate` 看到表  
6. `Create` + 在库里 `SELECT` 看到行  

先不要上 compose、不要上复杂迁移工具。跑通后再工程化。

---

## 7. 常见坑

| 现象 | 原因 / 处理 |
|------|-------------|
| 连接失败 `connection refused` | MySQL 还没 ready，等一会或看 `docker logs` |
| 连不上、密码错 | 密码要和 `MYSQL_ROOT_PASSWORD` 一致 |
| host 写成 `mysql` | 那是 compose 服务名；本机 Go 程序要用 `127.0.0.1` |
| 端口占用 | Mac 已有 MySQL 占了 3306，改映射如 `-p 3307:3306`，配置也改 3307 |
| `AutoMigrate` 后没表 | 连错库了，确认 `database: book` |
| 容器删了数据没了？ | 用了 named volume 一般还在；别随手 `docker volume rm` |

---

## 8. 和后面文档的关系

- MySQL 命令速查 → `MySQL常用速查.md`
- GORM 常用 API → `GORM常用速查.md`
- Docker 速查 → `Docker常用速查.md`
