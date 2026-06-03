package tools

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

type TimeInput struct{}

func TimeTool(ctx context.Context) (tool.InvokableTool, error) {
	return utils.InferTool("get_current_time",
		"Get current system time in multiple formats. Returns system time for Asia/Shanghai timezone.",
		func(ctx context.Context, input TimeInput) (string, error) {
			loc, _ := time.LoadLocation("Asia/Shanghai")
			now := time.Now().In(loc)
			return fmt.Sprintf("Current time: %s, Unix: %d", now.Format("2006-01-02 15:04:05 MST"), now.Unix()), nil
		},
	)
}
