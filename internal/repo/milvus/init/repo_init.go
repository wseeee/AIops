package initMilvusRepo

import (
	"OnCallAgent/pkg/config"
	"context"
	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

func NewMilvusClient(ctx context.Context, config *config.Config) (*milvusclient.Client, error) {
	return milvusclient.New(ctx, &milvusclient.ClientConfig{
		Address: config.Milvus.Address,
		DBName:  config.Milvus.DBname,
	})
}
