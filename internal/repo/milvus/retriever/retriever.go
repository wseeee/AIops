package retriever

import (
	"context"

	milvus2 "github.com/cloudwego/eino-ext/components/retriever/milvus2"
	"github.com/cloudwego/eino-ext/components/retriever/milvus2/search_mode"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

type RetrieverServer interface {
	NewRetrieverServer(ctx context.Context, collectionName string, scoreThreshold float64, limit int) (*milvus2.Retriever, error)
}

type retrieverServer struct {
	client  *milvusclient.Client
	embeder embedding.Embedder
}

func NewRetrieverServer(ctx context.Context, client *milvusclient.Client, embeder embedding.Embedder) RetrieverServer {
	return &retrieverServer{
		client:  client,
		embeder: embeder,
	}
}

func (rs *retrieverServer) NewRetrieverServer(ctx context.Context, collectionName string, scoreThreshold float64, limit int) (*milvus2.Retriever, error) {
	return milvus2.NewRetriever(ctx, &milvus2.RetrieverConfig{
		Client:      rs.client,
		Collection:  collectionName,
		Embedding:   rs.embeder,
		VectorField: "vector",
		TopK:        limit,
		SearchMode:  search_mode.NewApproximate(milvus2.COSINE),
	})
}
