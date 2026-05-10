package main

import (
	"context"
	"fmt"
	"time"
)

// doWork 模拟耗时操作：在 ctx 取消或超时时立刻返回 ctx.Err()。
func doWork(ctx context.Context, workID int, d time.Duration) error {
	select {
	case <-time.After(d):
		fmt.Println("工作正常完成 ", workID)
		return nil
	case <-ctx.Done():
		fmt.Println("done ", workID, ctx.Err())
		return ctx.Err()
	}
}

func main() {
	// 500ms 后 ctx 自动取消；子操作若未结束会收到 context.DeadlineExceeded。
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	go func() {
		if err := doWork(ctx, 1, 2*time.Second); err != nil {
			fmt.Println("结束原因:", err)
		}
	}()
	go func() {
		if err := doWork(ctx, 2, 5*time.Second); err != nil {
			fmt.Println("结束原因:", err)
		}
	}()
	go func() {
		if err := doWork(ctx, 3, 1*time.Second); err != nil {
			fmt.Println("结束原因:", err)
		}
	}()
	time.Sleep(20 * time.Second)
}
