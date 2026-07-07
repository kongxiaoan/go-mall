
用户注册请求的完整调用链：
```azure
HTTP 请求
  ↓
Gin Router
  ↓
UserHandler.Register
  ↓
UserService.Register
  ↓
UserRepository.Create
  ↓
内存 map 保存用户
  ↓
response.Success 返回 JSON
// 对应代码
router.go
    ↓
user_handler.go
    ↓
user_service.go
    ↓
user_repository.go
    ↓
user.go
```

### 三层结构
> handler 只关心 HTTP
> 
> service 只关心业务逻辑
> 
> repository 只关心数据存储

- Handler 层
  职责：

1. 接收 HTTP 请求
2. 解析参数
3. 调用 service
4. 返回 HTTP 响应

不应该做：

1. 不直接操作数据库
2. 不写复杂业务逻辑
3. 不关心数据怎么存

- Service 层
  职责：

1. 处理业务规则
2. 参数校验
3. 调用 repository
4. 组合多个数据操作

比如注册逻辑：

1. 用户名不能为空
2. 密码不能少于 6 位
3. 昵称为空时默认用用户名
4. 调用 repository 保存用户
- Repository 层
  职责：

1. 存数据
2. 查数据
3. 屏蔽底层存储细节

当前版本底层是：

内存 map


Go 的 map 遍历顺序固定吗？
> 不固定。
> 
```azure
为什么 map 并发读写需要加锁？
Go 原生 map 不是并发安全的。
多个请求同时读写 map，可能出现：
fatal error: concurrent map read and map write
所以我们用了：
sync.RWMutex
读操作：
r.mu.RLock()
defer r.mu.RUnlock()
写操作：
r.mu.Lock()
defer r.mu.Unlock()
```

```azure
1. GORM 是什么？
GORM 是 Go 语言常用的 ORM 框架。
ORM 的意思是：
Object Relational Mapping
对象关系映射
简单说：
Go 结构体 <-> MySQL 表
例如：
type User struct {
	ID       int64
	Username string
}
对应数据库表：
CREATE TABLE users (
    id BIGINT,
    username VARCHAR(64)
);
```

```azure
viper 是什么？

viper 是 Go 生态常用的配置管理库。

它可以读取：

1. yaml
2. json
3. toml
4. env 环境变量
5. 命令行参数
6. 远程配置中心

我们当前只用它读取本地 yaml 文件。

2. 为什么需要配置文件？

第四版里 MySQL 配置写在代码里：

Password: "123456"
Database: "go_mall"
Port: "8080"

这样有几个问题：

1. 修改配置必须改代码
2. 开发环境、测试环境、生产环境不好区分
3. 密码、地址等敏感信息不应该硬编码
4. Docker/K8s 部署时不灵活

配置文件的作用是：

代码不变，只改配置，就能切换环境
3. mapstructure 是什么？

例如：

type Config struct {
	Server ServerConfig `mapstructure:"server"`
}

它告诉 viper：

把 yaml 里的 server 映射到 Config.Server

yaml：

server:
  port: "8080"

Go 结构体：

type ServerConfig struct {
	Port string `mapstructure:"port"`
}

最终会解析成：

cfg.Server.Port == "8080"
4. viper.SetConfigName("config")
表示配置文件名叫：
config
不包含后缀。
5. viper.SetConfigType("yaml")
表示配置文件类型是：
yaml
6. viper.AddConfigPath("./configs")
表示配置文件在：
项目根目录/configs
所以你必须在项目根目录运行：
go run cmd/server/main.go
如果你进入 cmd/server 目录再运行，可能会找不到配置文件。
```

### 缓存穿透
### 缓存雪崩隐患