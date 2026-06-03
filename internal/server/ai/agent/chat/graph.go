package chat

import (
	"OnCallAgent/internal/server/ai/tools"
	"OnCallAgent/pkg/config"
	"context"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	milvus_retriever "github.com/cloudwego/eino-ext/components/retriever/milvus2"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type UserMessage struct {
	ID      string
	Query   string
	History []*schema.Message
}

type chatServer struct {
	config    *config.Config
	retriever *milvus_retriever.Retriever
	model     *openai.ChatModel
}

func NewChatServer(retriever *milvus_retriever.Retriever, config *config.Config, model *openai.ChatModel) *chatServer {
	return &chatServer{
		config:    config,
		retriever: retriever,
		model:     model,
	}
}

func (u *chatServer) BuildChatAgent(ctx context.Context) (compose.Runnable[*UserMessage, *schema.Message], error) {
	const (
		InputToRag   = "InputToRag"
		InputToChat  = "InputToChat"
		ChatTemplate = "ChatTemplate"
		Retriever    = "Retriever"
		ReactAgent   = "ReactAgent"
	)

	g := compose.NewGraph[*UserMessage, *schema.Message]()

	err := g.AddLambdaNode(InputToRag, compose.InvokableLambda(func(ctx context.Context, input *UserMessage) (string, error) {
		return input.Query, nil
	}))
	if err != nil {
		return nil, err
	}

	err = g.AddLambdaNode(InputToChat, compose.InvokableLambda(func(ctx context.Context, input *UserMessage) (map[string]any, error) {
		return map[string]any{
			"content": input.Query,
			"history": input.History,
			"date":    time.Now().Format("2006-01-02 15:04:05"),
		}, nil
	}))
	if err != nil {
		return nil, err
	}

	// RAG 召回，输出 Key 定义为 documents
	err = g.AddRetrieverNode(Retriever, u.retriever, compose.WithOutputKey("documents"))
	if err != nil {
		return nil, err
	}

	// 拼接 Prompt 模版与上下文
	tmpl := prompt.FromMessages(schema.FString,
		schema.SystemMessage(`You are a helpful On-Call assistant. 
Current Date: {date}
=== Relevant Documents ===
{documents}
==========================`),
		schema.MessagesPlaceholder("history", false),
		schema.UserMessage("{content}"),
	)
	err = g.AddChatTemplateNode(ChatTemplate, tmpl)
	if err != nil {
		return nil, err
	}

	// 初始化工具集并生成 ReactAgent 节点
	timeT, err := tools.TimeTool(ctx)
	if err != nil {
		return nil, err
	}
	ragT, err := tools.RetrieveTool()
	if err != nil {
		return nil, err
	}
	promT, err := tools.NewPrometheusAlertsTool(u.config.GetPrometheusURL())
	if err != nil {
		return nil, err
	}

	reactAgent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: u.model, // 绑定实际传入的 Model，防止运行时 panic
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: []tool.BaseTool{timeT, ragT, promT},
		},
	})
	if err != nil {
		return nil, err
	}

	reactLambda, err := compose.AnyLambda(reactAgent.Generate, reactAgent.Stream, nil, nil)
	if err != nil {
		return nil, err
	}
	err = g.AddLambdaNode(ReactAgent, reactLambda)
	if err != nil {
		return nil, err
	}

	// 连线
	err = g.AddEdge(compose.START, InputToRag)
	if err != nil {
		return nil, err
	}
	err = g.AddEdge(compose.START, InputToChat)
	if err != nil {
		return nil, err
	}
	err = g.AddEdge(InputToRag, Retriever)
	if err != nil {
		return nil, err
	}
	err = g.AddEdge(Retriever, ChatTemplate)
	if err != nil {
		return nil, err
	}
	err = g.AddEdge(InputToChat, ChatTemplate)
	if err != nil {
		return nil, err
	}
	err = g.AddEdge(ChatTemplate, ReactAgent)
	if err != nil {
		return nil, err
	}
	err = g.AddEdge(ReactAgent, compose.END)
	if err != nil {
		return nil, err
	}

	return g.Compile(ctx, compose.WithGraphName("ChatAgent"))
}
