package withctx

import (
	"context"
	"fmt"
	"time"
)

func enrichContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, "request-id", "value")
}

func printContext(ctx context.Context) {
	rID := ctx.Value("request-id")
	for {
		select {
		case <-ctx.Done():
			fmt.Println("done", rID)
			fmt.Println("time out")
			return
		default:
			fmt.Println("Print something")
		}
		time.Sleep(500 * time.Millisecond)
	}
}
func RunContext() {
	fmt.Println("Go context")
	//ctx := context.Background()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ctx = enrichContext(ctx)
	go printContext(ctx)
	select {
	case <-ctx.Done():
		fmt.Println("donedonedone")
	}
	time.Sleep(2 * time.Second)
}
