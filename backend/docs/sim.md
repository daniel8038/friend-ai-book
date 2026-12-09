前端访问进入router

router找handler handler 找service -> repo

为了架构分离 使用依赖注入的方式 将service从handler抽离出来

```golang

type struct UserRepo {
    db *gorm.db
}
// 创建构造函数
func NewUserRepo (db *gorm.db) *UserRepo {
  return &UserRepo{db:db}
}
// 实现结构体方法

// Create 创建用户
func (r *UserRepo) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

type struct UserService {
    db *repo.UserRepo
}

type struct UserHandler {
    UserSvc *service.UserService
}
// ..... 省略代码

// 进行依赖注入

userHandler := handler.NewUserHandler(service.NewUserService(repository.NewUserRepo(db)))
// 依赖注入之后 就有了 职责分离 与 链式调用
```
