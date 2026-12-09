# maligo

maligo 是把 mago/EasyGo 的公共抽象模块化、底层换成 **Laravel Go**（`go.laravel.com`）
的框架库。module 固定为 `github.com/maliboot/maligo`。

- 响应统一 `{code,msg,data}`，成功 `code=0`，错误码为 5 位 int（前 2 位模块 + 后 3 位顺序）。
- 命名统一 `req`/`resp`（不出现 dto/vo），目录单数（`repo`/`do`/`route`）。
- HTTP 恒为 200，仅服务器异常（`10005`）返回 500。

## 包结构

| 包 | 说明 | 底层 Laravel Go 能力 | 对齐的 mago 抽象 |
|----|------|---------------------|-----------------|
| `error` | 统一业务错误 `AppError{Code,Msg}` + 5 位错误码 + 码↔消息注册表 | — | `error.go` + `errorcode.go` |
| `response` | 响应信封 `Resp{Code,Msg,Data}` + `Ok`/`Fail` | `web.JSON`（net/http） | `response.go` |
| `pagination` | 分页响应体 `PageResp[T]`（list/total/pageIndex/pageSize） | `pagination.Paginator` | `pagination.go` + `pagevo.go` |
| `req` | 入参基类（可选 UserId/RequestId） | `web.Request` 绑定 | `dto.go`（AbstractDTO） |
| `resp` | 出参基类（标记） | — | `viewobject.go`（AbstractViewObject） |
| `do` | 数据对象基类（id/created_at/updated_at/deleted_at） | `model` 底座 | `dataobject.go` |
| `repo` | 合并读写仓储（CRUD/分页/事务/软删除） | `model.Query` + `db.Transaction` | `repository.go`+`cmdrepository.go`+`qryrepository.go`（合并，去掉 Entity） |
| `route` | 注解路由生成器（`maligo:route:generate` 命令） | `routing.Router` + `console` | easycli 的 `mbast` 扫描器 + `wire.tmpl` |
| `monitor` | OS 运行时监控 | — | `autoloadx/osruntime.go`（gopsutil） |
| `mask` | 数据脱敏/加签（RSA + 3DES） | — | `mask/` |
| `emqx` | MQTT 客户端 | — | `emqx/`（paho.mqtt.golang） |

不单独建这些模块（Laravel Go 已有原生替代）：logx/httpx/queuex/dispatcher/copool/filex、
usercontext、app/server/http（bootstrap 吸收）、entity。

## 约定

- 成功：`code=0`，`msg="ok"`，`data` 恒为对象。
- 错误码模块前缀：`10`=common、`11`=user；扩展码在业务侧 `init()` 里调用
  `error.InitErrorCodeMsg` 注册。
- 具体 DO 嵌入 `do.DataObject`，并可选实现 `TableName() string` 覆盖表名；仓储直接操作 DO。
- 仓储读取自动过滤 `deleted_at IS NULL`，删除为软删除（写 `deleted_at`）。
- 事务用 `db.Transaction` / 仓储的 `WithTransaction`，连接取自 `context.Context`。

## 注解路由

控制器与动作方法用注释注解标记，`maligo:route:generate` 扫描后生成
`routing.Router` 注册代码：

```go
package user

// #[Controller("/api/user")]
type UserController struct{}

// #[RequestMapping("create", "post")]
func (c *UserController) Create(r *web.Request) *web.Response { /* ... */ }
```

生成：

```go
route.Post("/api/user/create", (&user.UserController{}).Create)
```

在 `bootstrap/app.go` 的 `laravel.Options.Commands` 里注册 `&route.Generate{}` 后即可运行：
`go run . maligo:route:generate --dir . --out routes/generated.go`。
