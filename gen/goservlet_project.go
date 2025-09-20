package gen

import (
	cors "github.com/gin-contrib/cors"
	gin "github.com/gin-gonic/gin"
	biz "github.com/wanjm/gosdemo/sys/biz"
	reflect "reflect"
	sync "sync"
)

type Response struct {
	Code    int         "json:\"code\""
	Message string      "json:\"message,omitempty\""
	Object  interface{} "json:\"obj,omitempty\""
}

type Config struct {
	CertFile   string
	KeyFile    string
	Cors       bool
	Addr       string
	ServerName string
}

func getAddr[T any](a T) *T {
	return &a
}

type server struct {
	filters       gin.HandlersChain
	routerInitors []func(*gin.Engine)
}

var servers map[string]*server

func Run(config ...Config) *sync.WaitGroup {
	prepare()
	var wg sync.WaitGroup
	for _, c := range config {
		wg.Add(1)
		go run(&wg, c)
	}
	return &wg
}
func run(wg *sync.WaitGroup, config Config) {
	var router *gin.Engine = gin.New()
	router.ContextWithFallback = true
	if config.Cors {
		config := cors.DefaultConfig()
		config.AllowAllOrigins = true
		config.AllowHeaders = append(config.AllowHeaders, "*")
		router.Use(cors.New(config))
	}
	register(config.ServerName, router)
	if config.CertFile != "" {
		router.RunTLS(config.Addr, config.CertFile, config.KeyFile)
	} else {
		router.Run(config.Addr)
	}
	wg.Done()
}

const TraceId = "TraceId"

var (
	__global__0 *biz.User
)

func initVariable() {
	__global__0 = &biz.User{}
}

var nameValue map[string]interface{}
var typeValue map[reflect.Type]interface{}

func GetValue(value any) {
	// 检查是否为指针类型（否则无法设置值）
	val := reflect.ValueOf(value)
	if val.Kind() != reflect.Ptr || val.IsNil() {
		return // 不是指针或指针为nil，无法设置值
	}
	// 获取指针指向的元素类型
	t := val.Elem().Type()
	// 查找对应的值
	if v, ok := typeValue[t]; ok {
		// 设置值
		val.Elem().Set(reflect.ValueOf(v))
	}
}

// GetValueByName
func GetValueByName(name string) any {
	return nameValue[name]
}
func PrepareTest() {
	Prepare()
	typeValue = make(map[reflect.Type]interface{})
	nameValue = make(map[string]interface{})

	nameValue[""] = __global__0

	typeValue[reflect.TypeOf(__global__0)] = __global__0

}
func initServer() {
	servers = make(map[string]*server)

	servers["servlet"] = &server{
		filters:       gin.HandlersChain{},
		routerInitors: []func(*gin.Engine){init_servlet_biz_User_router},
	}

}

func register(name string, router *gin.Engine) {
	server := servers[name]
	if server.filters != nil {
		router.Use(server.filters...)
	}
	for _, routerInitor := range server.routerInitors {
		routerInitor(router)
	}
}

// gened by mp.genPrepare
func Prepare() {
	//from mp.InitFuncs4All
	initVariable()
}

func prepare() {
	Prepare()
	//from mp.InitFuncs4Server
	initServer()
}

// gened by mp.genPrepare
