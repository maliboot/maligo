package attribute

// Controller 注解：标记控制器并声明路由前缀，可带 auth 与 middlewares。
// 形如 #[Controller("/api/user")] 或
// #[Controller(prefix: "/api/user", auth: "user/adapter/http.Auth",
// middlewares: "user/adapter/http.Log")]。
type Controller struct {
	Prefix      string
	Auth        string
	Middlewares []string
}

// Name 返回注解名。
func (c *Controller) Name() string { return "Controller" }

// FQN 返回注解全限定名。
func (c *Controller) FQN() string { return "Controller" }

// InitArgs 解析注解参数（支持位置参数或命名参数）。
func (c *Controller) InitArgs(args map[string]string) Attribute {
	if path, ok := args["0"]; ok {
		c.Prefix = path
		if auth, ok := args["1"]; ok {
			c.Auth = auth
		}
		if middlewares, ok := args["2"]; ok {
			c.Middlewares = formatMiddlewaresDoc(middlewares)
		}
		return c
	}

	if path, ok := args["prefix"]; ok {
		c.Prefix = path
	}
	if auth, ok := args["auth"]; ok {
		c.Auth = auth
	}
	if middlewares, ok := args["middlewares"]; ok {
		c.Middlewares = formatMiddlewaresDoc(middlewares)
	}
	return c
}
