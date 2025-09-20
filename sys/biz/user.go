package biz

import (
	"context"

	"github.com/wanjm/gosdemo/sys/dal"
	"github.com/wanjm/gosdemo/sys/schema"
)

// @gos type="servlet"
type User struct {
	UserDal *dal.UserDal
}

// @gos url="user/say_hello"; title="say hello"
func (u *User) SayHello(ctx context.Context, req *schema.Hello) (schema.HelloResp, error) {
	return schema.HelloResp{Word: "hello " + req.Name}, nil
}

// @gos url="user/query/:Name"; title="say hello"
func (u *User) QueryUser(ctx context.Context, req *schema.Hello) (schema.HelloResp, error) {
	return schema.HelloResp{Word: "hello " + req.Name}, nil
}

// @gos url="user/tk/get_info"; title="service need to check token"
func (u *User) GetInfo(ctx context.Context, req *schema.Hello) (schema.HelloResp, error) {
	return schema.HelloResp{Word: "hello " + req.Name}, nil
}
