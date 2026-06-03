package indexer

import (
	"context"

	"github.com/milvus-io/milvus/client/v2/column"
	"github.com/milvus-io/milvus/client/v2/entity"
	"github.com/milvus-io/milvus/client/v2/index"
	"github.com/milvus-io/milvus/client/v2/milvusclient"
)

const CollectionName = "oncallagent"

type MilvusIndexerServer interface {
	NewMilvusIndexer(ctx context.Context) error
	AddVector(ctx context.Context, docIDs []string, vectors [][]float32, contents []string) error
}

type milvusIndexerServer struct {
	client *milvusclient.Client
}

func NewMilvusIndexerServer(client *milvusclient.Client) MilvusIndexerServer {
	return &milvusIndexerServer{client: client}
}

func (m *milvusIndexerServer) NewMilvusIndexer(ctx context.Context) error {
	has, err := m.client.HasCollection(ctx, milvusclient.NewHasCollectionOption(CollectionName))
	if err != nil {
		return err
	}
	if has {
		_ = m.client.DropCollection(ctx, milvusclient.NewDropCollectionOption(CollectionName))
	}

	schema := &entity.Schema{
		CollectionName: CollectionName,
		Description:    "OnCallAgent RAG Collection",
		AutoID:         false,
		Fields: []*entity.Field{
			{
				Name:       "id",
				DataType:   entity.FieldTypeVarChar,
				PrimaryKey: true,
				AutoID:     false,
				TypeParams: map[string]string{"max_length": "64"},
			},
			{
				Name:       "vector",
				DataType:   entity.FieldTypeFloatVector,
				TypeParams: map[string]string{"dim": "2048"},
			},
			{
				Name:       "content",
				DataType:   entity.FieldTypeVarChar,
				TypeParams: map[string]string{"max_length": "65535"},
			},
		},
	}

	err = m.client.CreateCollection(ctx, milvusclient.NewCreateCollectionOption(CollectionName, schema))
	if err != nil {
		return err
	}

	// 构建余弦相似度索引类型 (COSINE)
	idx := index.NewIvfFlatIndex(entity.COSINE, 8)

	task, err := m.client.CreateIndex(ctx, milvusclient.NewCreateIndexOption(CollectionName, "vector", idx))
	if err != nil {
		return err
	}
	err = task.Await(ctx)
	if err != nil {
		return err
	}

	loadTask, err := m.client.LoadCollection(ctx, milvusclient.NewLoadCollectionOption(CollectionName))
	if err != nil {
		return err
	}
	return loadTask.Await(ctx)
}

func (m *milvusIndexerServer) AddVector(ctx context.Context, docIDs []string, vectors [][]float32, contents []string) error {
	idColumn := column.NewColumnVarChar("id", docIDs)
	vectorColumn := column.NewColumnFloatVector("vector", 2048, vectors)
	contentColumn := column.NewColumnVarChar("content", contents)

	option := milvusclient.NewColumnBasedInsertOption(CollectionName).WithColumns(idColumn, vectorColumn, contentColumn)
	_, err := m.client.Insert(ctx, option)
	if err != nil {
		return err
	}

	flushTask, err := m.client.Flush(ctx, milvusclient.NewFlushOption(CollectionName))
	if err != nil {
		return err
	}
	return flushTask.Await(ctx)
}
