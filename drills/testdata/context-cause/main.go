package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(errors.New("disk full"))
	cancel(errors.New("too late"))
	fmt.Println(ctx.Err())
	fmt.Println(context.Cause(ctx))

	child, stop := context.WithTimeout(ctx, time.Hour)
	defer stop()
	fmt.Println(child.Err(), context.Cause(child))
}
