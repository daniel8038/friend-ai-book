- 初始化 相关目录
- 定义程序入口
- 创建gin web
- 初始化配置 logger 程序基础配置
- 工程化 res ...
- gorm数据库 设置 docker基础使用
- model设计
- 自定义类型配合常量const 做枚举 也可配合 iota
- 表设计思路 各种gorm的键是做什么的
- 表关系 = 用 ID 把表连起来 ID对应与归属问题
  一对多：
  一个 Friend.ID → 多条 Account（Account.FriendID = Friend.ID）

  多对多：
  一个 Friend.ID → 多个 Group.ID
  一个 Group.ID → 多个 Friend.ID
  两边都多 → 中间表 friend_groups 专门记 (friend_id, group_id)

- 主键与外键
  主键：本表一行数据的唯一标识（如 friends.id）
  外键（表字段）：本表里存的「对方表主键」，用来表达归属/指向
  例：accounts.friend_id 存的是 friends.id，表示这个账号属于哪个好友
  注意区分 GORM 的 foreignKey tag（写在 Friend.Accounts 上）：
  那只是说明书，告诉从 Friend 联查时用 Account 的哪个字段；
  不会在 friends 表加列；Account 自己增删改查也不依赖这个 tag

- 业务请求链路（分层） 注意指针的使用 避免数据拷贝 改不掉原对象
  前端发 HTTP → middleware（日志/鉴权等）→ router 匹配路径
  → handler 收参、校验、调业务
  → service 写业务逻辑（可开事务）
  → repository 只跟数据库打交道（GORM）
  → model 表结构
  返回时：repository → service → handler → response 统一包装 → 前端
- JWT 签发与解析
  实现登录接口并进行路由分组
  处理JWTAuth中间件
  user_id 注入context 实现数据隔离
- jwt中间件
  c.Abort()终止 c.Next()放行
  标准格式 Bearer token
  校验
  auth路由鉴权保护
- **重点**CURD 全流程
  同样流程
  router
  handler
  service
  repo
  db
  Friend / Account 模型与多对对关系
  好友 CURD 接口 (RESTFUL)
  分页列表 + 关键词 / 分组 / 温度筛选
  创建好友事务 (关联账号、分组、标签)
  关系表的更新方式
- 胖service受ctrl er
  handler处理路由只接受req返回res repo只做数据库操作 service层才是真正业务规则
- 控制台接口 Gorm聚合查询 统计结果Redis缓存
  → 先读：`backend/sdocs/Redis学习手册.md`（概念→何时用→CLI→Cache-Aside→动手步骤→验收）
