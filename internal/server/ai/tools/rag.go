package tools

import (
	"context"
	"sync"

	milvus_retriever "github.com/cloudwego/eino-ext/components/retriever/milvus2"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

var (
	ragToolGlobal *milvus_retriever.Retriever
	mu            sync.Mutex
)

func InitRAGTool(retriever *milvus_retriever.Retriever) {
	mu.Lock()
	defer mu.Unlock()
	ragToolGlobal = retriever
}

type RetrieveRequest struct {
	Query string `json:"query" jsonschema:"description=The query key string to search in internal documents"`
}

func RetrieveTool() (tool.InvokableTool, error) {
	return utils.InferTool("query_internal_docs",
		"Search internal documentation and knowledge base for relevant troubleshooting steps.",
		func(ctx context.Context, input RetrieveRequest) ([]*schema.Document, error) {
			return ragToolGlobal.Retrieve(ctx, input.Query)
		},
	)
}
