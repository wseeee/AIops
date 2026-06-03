package main

import (
	"OnCallAgent/internal/handler"
	indexerr "OnCallAgent/internal/repo/milvus/indexer"
	initMilvusRepo "OnCallAgent/internal/repo/milvus/init"
	"OnCallAgent/internal/repo/milvus/retriever"
	"OnCallAgent/internal/server/ai/agent/chat"
	knowledgeindex "OnCallAgent/internal/server/ai/agent/knowledge_index"
	"OnCallAgent/internal/server/ai/embeder"
	"OnCallAgent/internal/server/ai/model"
	"OnCallAgent/internal/server/chatServer"
	"OnCallAgent/pkg/config"
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()

	// 1. 初始化配置
	cfg, err := config.InitConfig("./config/config.yaml")
	if err != nil {
		panic(err)
	}

	// 2. 初始化 Milvus V2 客户端
	milvusClient, err := initMilvusRepo.NewMilvusClient(ctx, cfg)
	if err != nil {
		panic(err)
	}

	// 3. 初始化 OpenAI 兼容大语言模型
	openaiModel, err := model.NewOpenaiModel(ctx, cfg)
	if err != nil {
		panic(err)
	}

	// 4. 初始化 Volcano Engine Ark 向量服务
	embedderVal, err := embeder.NewEmbedder(ctx, cfg)
	if err != nil {
		panic(err)
	}
	embServer := embeder.NewEmbeddingServer(embedderVal)

	// 5. 初始化 Milvus 数据库包装层与检索器
	indexerServer := indexerr.NewMilvusIndexerServer(milvusClient)
	// 初始化时如果集合存在则重建集合
	err = indexerServer.NewMilvusIndexer(ctx)
	if err != nil {
		panic(err)
	}

	retrieverCreator := retriever.NewRetrieverServer(ctx, milvusClient, embedderVal)
	milvusRetriever, err := retrieverCreator.NewRetrieverServer(ctx, "oncallagent", 0.5, 2)
	if err != nil {
		panic(err)
	}

	// 6. 初始化 RAG 知识索引构建器
	ragIndexPipeline := knowledgeindex.NewKnowledgeIndex(embServer, indexerServer)
	ragRunnable, err := ragIndexPipeline.NewGraph(ctx)
	if err != nil {
		panic(err)
	}

	// 7. 初始化会话 Agent (将构建好的 openaiModel 注入进去)
	chatAgentCreator := chat.NewChatServer(milvusRetriever, cfg, openaiModel)
	chatRunnable, err := chatAgentCreator.BuildChatAgent(ctx)
	if err != nil {
		panic(err)
	}
	chatSrv := chatServer.NewChatServer(chatRunnable)

	// 8. API 控制器映射
	fileHandler := handler.NewFileHandler("./docs/", ragRunnable)
	chatHandler := handler.NewChatHandler(chatSrv)

	r := gin.Default()
	r.POST("/upload", fileHandler.Upload())
	r.POST("/chat", chatHandler.Chat())

	// 9. 启动系统
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	fmt.Printf("OnCallAgent started on %s\n", addr)
	_ = r.Run(addr)
}
