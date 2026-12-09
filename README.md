# maligo

maligo 是把 mago/EasyGo 的公共抽象**模块化**、底层换成 **Laravel Go**（`go.laravel.com`）的框架库。

- module 固定 `github.com/maliboot/maligo`，Go 1.27，底层 `go.laravel.com v0.3.0`。
- 配套参考实现：`maligo-skeleton`（user 示例，第一个消费者）。

## 设计原则：减法 + 换底

| 动作 | 内容 |
|---|---|
| **减法** | 去掉 DDD 重量级仪式：domain Gateway 接口代理、Cmd/Qry 读写分离、Entity、wire DI、dto/vo 命名 |
| **换底** | hertz/gorm/queuex 换成 Laravel Go 的 net/http、model、validation、hash、pagination、queue、task、file storage、logging |
| **保留** | COLA 四层结构（作为组织纪律）、client 契约包（作为跨上下文边界）、注解路由 |

## 快速开始

```go
// go.mod
require github.com/maliboot/maligo v0.0.0
replace github.com/maliboot/maligo => ../maligo // 本地开发
```

一个消费方（如 maligo-skeleton）：
1. `replace` 指向本地 maligo。
2. 业务 DO 嵌 `do.DataObject`，仓储嵌 `repo.AbstractRepository[T]`。
3. handler 用 `response.JSON`/`response.JSONError` 回包，错误用 `error.New(code)`。
4. 路由用 `#[Controller]`/`#[RequestMapping]` 注解 + `maligo:route:generate` 生成。

## 模块总览

| 模块 | 作用 | 底层 Laravel Go 能力 | 对齐的 mago 抽象 |
|---|---|---|---|
| `error` | `AppError` + 5 位错误码 + 码↔msg 注册 | — | `error.go` + `errorcode.go` |
| `response` | 响应信封 `Resp{Code,Msg,Data}` + `Ok`/`Fail` | `web.JSON`（net/http） | `response.go` |
| `pagination` | 分页响应 `PageResp[T]`（list/total/pageIndex/pageSize） | `pagination.Paginator` | `pagination.go` + `pagevo.go` |
| `req` | 入参基类（可选 UserId/RequestId） | — | `dto.go`（AbstractDTO） |
| `resp` | 出参基类（标记） | — | `viewobject.go`（AbstractViewObject） |
| `do` | 数据对象基类（id/created/updated/deleted 软删） | `model` 底座 | `dataobject.go` |
| `repo` | 合并读写仓储（CRUD/分页/事务/软删） | `model.Query` + `db.Transaction` | `repository.go`+`cmdrepository.go`+`qryrepository.go`（合并，去 Entity） |
| `route` | `maligo:route:generate` 注解路由生成器 | `routing.Router` + `go/ast` | easycli 的 `mbast` + `wire.tmpl` |
| `monitor` | OS 运行时监控 | gopsutil + `runtime/metrics` | `autoloadx/osruntime.go` |
| `mask` | 数据脱敏/加签（RSA + 3DES） | 标准库 crypto | `mask/` |
| `emqx` | MQTT | paho.mqtt.golang | `emqx/` |

## 核心模块 API

### error —— 统一错误

```go
import "github.com/maliboot/maligo/error"

// AppError 实现 error 接口，Code 为 5 位错误码。
type AppError struct {
    Code int    `json:"code"`
    Msg  string `json:"msg"`
}

error.New(code)           // 用注册表默认消息构造
error.NewMsg(code, msg)   // 自定义消息
e.WithMsg(msg)            // 拷贝并覆盖消息
e.StatusCode()            // HTTP 状态码：仅 10005 返回 500，其余 200

// 错误码：前 2 位模块 + 后 3 位顺序；成功 code = 0
error.CodeSuccess     = 0     // 成功
error.CodeInvalidParams = 10004 // 非法的参数
error.CodeServerError   = 10005 // 服务器异常
error.CodeUserLoginFailed = 11001 // 用户或密码错误（用户模块 11）

// 业务方扩展：init() 里注册码↔msg
error.InitErrorCodeMsg(11006, "账号已被注册")
```

### response —— 响应信封

```go
import "github.com/maliboot/maligo/response"

type Resp struct {
    Code int    `json:"code"`
    Msg  string `json:"msg"`
    Data any    `json:"data"`
}

response.Ok(data)          // 成功信封（data nil 时填 {}）
response.Fail(err)         // 错误信封（AppError 透传，否则 10005）
response.FailCode(code,msg)
response.JSON(data)        // 直接转 *web.Response（成功）
response.JSONError(err)    // 直接转 *web.Response（10005 → HTTP 500）
```

### pagination —— 分页

```go
import "github.com/maliboot/maligo/pagination"

type PageResp[T any] struct {
    List      []T `json:"list"`
    Total     int `json:"total"`
    PageIndex int `json:"pageIndex"`
    PageSize  int `json:"pageSize"`
}

pagination.NewPageResp(p) // 把 Laravel Go 的 *pagination.Paginator[T] 包装成 PageResp
```

### req / resp —— 入参/出参基类

```go
import "github.com/maliboot/maligo/req"
import "github.com/maliboot/maligo/resp"

// 入参嵌 req.Req（获得 UserId/RequestId）
type RegisterReq struct {
    req.Req
    Account  string `json:"account"`
    Password string `json:"password"`
}

// 出参嵌 resp.Resp（标记）
type UserResp struct {
    resp.Resp
    ID    int64  `json:"id"`
    Email string `json:"email"`
}
```

### do / repo —— 数据对象 + 仓储

```go
import "github.com/maliboot/maligo/do"
import "github.com/maliboot/maligo/repo"

// DO 嵌 do.DataObject（id/created_at/updated_at/deleted_at 软删）
type User struct {
    do.DataObject
    Account  string `db:"account"`
    Password string `db:"password"`
}

// 仓储：一个 DO 一个 repo，读写都挂它
type UserRepo struct {
    repo.AbstractRepository[User]
}
```

`repo.Repository[T]` 接口 / `AbstractRepository[T]` 提供：

- `Find(ctx, id)`、`First(ctx, where)`、`Last(ctx, where)`、`Get(ctx, where, limit)`
- `Paginate(ctx, page, where, orderByRaw)` → Laravel Go `*pagination.Paginator[T]`
- `Create(ctx, m)`、`Update(ctx, id, values)`、`Delete(ctx, ids...)`（软删）
- `WithTransaction(ctx, fn)`（复用 Laravel Go `db.Transaction`，连接取自 ctx）

条件 `where` 为 `[][]string`（对齐 mago 写法）：`[列]`、`[列, 值]`、`[列, 操作符, 值]`；
操作符支持 `=`/`!=`/`>`/`>=`/`<`/`<=`/`IN`/`NOT IN`/`LIKE`/`RAW` 等（`IN` 值为逗号分隔字符串）。
读取自动过滤软删（`deleted_at IS NULL`），删除为写 `deleted_at`。

## 注解路由（route）

命令 `maligo:route:generate`，注册到 `laravel.Options.Commands` 即可：

```sh
go run . maligo:route:generate --dir . --out routes/generated.go --force
```

- `--dir`：要扫描的模块目录（含 go.mod），默认 `.`
- `--out`：生成文件路径，默认 `routes/generated.go`
- `--force`：强制覆盖已存在的生成文件

注解写法（入口 `<ctx>/adapter/http/route.go`）：

```go
// #[Controller("/api/user", auth: "jwt")]      // 控制器级 prefix/auth/middlewares
type UserController struct{}

// #[RequestMapping("get", "get")]              // 方法级 path/methods/auth/middlewares
func (c *UserController) Get(r *web.Request) *web.Response { return c.get(r) }
```

- `#[Controller]` 参数：`prefix` / `auth` / `middlewares`。
- `#[RequestMapping]` 参数：`path` / `methods` / `auth` / `middlewares`。
- `auth`/`middlewares` 引用形如 `user/adapter/http.Auth`（包路径.符号），被解析为
  一个**无参构造函数、返回 `web.Middleware`** 的中间件表达式，生成在 handler 之前。
  中间件顺序：`auth` 最外层 → 控制器级 → 方法级。

## 无替代保留模块

| 模块 | 说明 |
|---|---|
| `monitor` | OS 运行时监控（gopsutil 取系统内存 + `runtime/metrics` 取进程内存，`log/slog` 记日志） |
| `mask` | 数据脱敏/加签：RSA 加签验签 + 3DES ECB（纯标准库 crypto） |
| `emqx` | MQTT 客户端（paho.mqtt.golang，日志适配 `log/slog`） |

## 不提供的能力（Laravel Go 已有原生替代）

校验（`validation`）、hashing（`hash`）、队列（`queue`）、并发（`task`）、文件（`file storage`）、
日志（`log`）、HTTP 客户端（`httpclient`）—— 业务直接用 `go.laravel.com/*` 原生能力，maligo 不包一层。

同样不提供（被 Laravel Go 吸收或删除）：logx/httpx/queuex/dispatcher/copool/filex、usercontext、app/server/http（bootstrap 吸收）、entity。

## 约定

1. 命名统一 `req`/`resp`（不出现 dto/vo）、目录单数（`repo`/`do`/`migration`/`seeder`）。
2. 响应统一 `{code,msg,data}`，成功 `code=0`，HTTP 恒 200（仅 `10005` 500）。
3. 错误码 5 位 int，模块前缀 `10`=common、`11`=user，扩展在 `init()` 注册。
4. 一个 DO 一个 repo；读路径直出 resp；软删除。

## 参考资料

- 参考实现：`maligo-skeleton`（user 示例，含完整架构规范 README.md + llms.txt）
- 历史来源：mago（`../easybot-cloud/mago`）、EasyGo/easycli（`../easybot-cloud/EasyWork/EasyGo`）
- Laravel Go：https://laravel.com/go/docs
