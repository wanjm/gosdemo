package filter

import (
	"context"
	"net/http"
)

type filterContext interface {
	context.Context
	Next()
}

// @gos type="filter" group="servlet"; url="/tk/";
func CheckToken(c filterContext, request **http.Request) error {
	// code to check
	// if failed
	// return
	// else go to next;
	c.Next()
	return nil
}
