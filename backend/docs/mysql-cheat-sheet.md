# MySQL 常用命令速查

> 简洁版。Docker 里进客户端：  
> `docker exec -it book-mysql mysql -uroot -proot123`

---

## 库

```sql
SHOW DATABASES;              -- 看有哪些库
CREATE DATABASE book;        -- 建库
USE book;                    -- 切换当前库
DROP DATABASE book;          -- 删库（危险）
SELECT DATABASE();           -- 当前在哪个库
```

---

## 表

```sql
SHOW TABLES;                 -- 当前库有哪些表
DESC users;                  -- 看表结构（字段/类型）
SHOW CREATE TABLE users;     -- 看建表 SQL
DROP TABLE users;            -- 删表（危险）
```

---

## 增删改查

```sql
-- 增
INSERT INTO users (username, password) VALUES ('tom', '123');

-- 查
SELECT * FROM users;
SELECT id, username FROM users WHERE id = 1;
SELECT * FROM users LIMIT 10;

-- 改
UPDATE users SET password = '456' WHERE id = 1;

-- 删
DELETE FROM users WHERE id = 1;
```

---

## 条件 / 排序 / 统计

```sql
WHERE age > 18 AND name = 'tom';
ORDER BY id DESC;
LIMIT 5;
COUNT(*) / SUM(x) / AVG(x);
```

示例：

```sql
SELECT COUNT(*) FROM users;
SELECT * FROM users ORDER BY id DESC LIMIT 5;
```

---

## 用户与权限（少用，知道即可）

```sql
CREATE USER 'app'@'%' IDENTIFIED BY 'pass';
GRANT ALL ON book.* TO 'app'@'%';
FLUSH PRIVILEGES;
```

---

## Docker 相关（Mac 上看库）

```bash
docker exec -it book-mysql mysql -uroot -proot123
docker exec -it book-mysql mysql -uroot -proot123 -e "USE book; SHOW TABLES;"
docker logs book-mysql
docker stop / start / restart book-mysql
```

---

## 一句话对照

| 命令 | 意思 |
|------|------|
| `SHOW` | 查看有什么 |
| `USE` | 进某个库 |
| `DESC` | 看表结构 |
| `SELECT` | 查 |
| `INSERT` | 增 |
| `UPDATE` | 改 |
| `DELETE` | 删行 |
| `DROP` | 删库/删表（更危险） |
