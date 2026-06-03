package planexecutereplan

import (
	"OnCallAgent/internal/server/ai/tools"
	"OnCallAgent/pkg/config"
	"context"

	"github.com/cloudwego/eino-ext/components/model/openai"
	milvus_retriever "github.com/cloudwego/eino-ext/components/retriever/milvus2"
	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/adk/prebuilt/planexecute"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

func BuildPlanExecuteReplanAgent(ctx context.Context, query string, cfg config.Config, model *openai.ChatModel, retriever *milvus_retriever.Retriever) (string, []string, error) {
	// 动态关联 RAG Retriever
	tools.InitRAGTool(retriever)

	// 1. Planner 规划器
	planner, _ := planexecute.NewPlanner(ctx, &planexecute.PlannerConfig{ToolCallingChatModel: model})

	// 2. Replanner 重规划器
	replanner, _ := planexecute.NewReplanner(ctx, &planexecute.ReplannerConfig{ChatModel: model})

	// 3. Executor 执行器（绑定工具）
	timeT, _ := tools.TimeTool(ctx)
	ragT, _ := tools.RetrieveTool()
	promT, _ := tools.NewPrometheusAlertsTool(cfg.GetPrometheusURL())

	executor, _ := planexecute.NewExecutor(ctx, &planexecute.ExecutorConfig{
		Model: model,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: []tool.BaseTool{timeT, ragT, promT},
			},
		},
		MaxIterations: 10,
	})

	// 4. 组装 ADK 智能体
	agent, _ := planexecute.New(ctx, &planexecute.Config{
		Planner:   planner,
		Executor:  executor,
		Replanner: replanner,
	})

	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
	iter := runner.Run(ctx, []adk.Message{{Role: schema.User, Content: query}})

	var details []string
	var lastMsg string
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return "", nil, event.Err
		}
		if event.Output != nil {
			msg, _ := event.Output.MessageOutput.GetMessage()
			lastMsg = msg.Content
			details = append(details, msg.Content)
		}
	}
	return lastMsg, details, nil
}
