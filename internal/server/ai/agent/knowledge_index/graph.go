package knowledgeindex

import (
	"OnCallAgent/internal/repo/milvus/indexer"
	"OnCallAgent/internal/server/ai/embeder"
	"context"
	"strings"
	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
)

const (
	FileLoader       = "FileLoader"
	MarkdownSplitter = "MarkdownSplitter"
	MilvusIndexer    = "MilvusIndexer"
)

type knowledgeIndex struct {
	embederServer embeder.EmbeddingServer
	milvusServer  indexer.MilvusIndexerServer
}

func NewKnowledgeIndex(emb embeder.EmbeddingServer, mv indexer.MilvusIndexerServer) *knowledgeIndex {
	return &knowledgeIndex{embederServer: emb, milvusServer: mv}
}

func (k *knowledgeIndex) NewGraph(ctx context.Context) (compose.Runnable[document.Source, bool], error) {
	g := compose.NewGraph[document.Source, bool]()
	
	loader, err := k.NewFileLoader(ctx)
	if err != nil { return nil, err }
	err = g.AddLoaderNode(FileLoader, loader)
	if err != nil { return nil, err }

	splitter, err := k.NewSplitMarkdown(ctx)
	if err != nil { return nil, err }
	err = g.AddDocumentTransformerNode(MarkdownSplitter, splitter)
	if err != nil { return nil, err }

	err = g.AddLambdaNode(MilvusIndexer, compose.InvokableLambda(k.textToMilvusIndex()))
	if err != nil { return nil, err }

	err = g.AddEdge(compose.START, FileLoader)
	if err != nil { return nil, err }
	err = g.AddEdge(FileLoader, MarkdownSplitter)
	if err != nil { return nil, err }
	err = g.AddEdge(MarkdownSplitter, MilvusIndexer)
	if err != nil { return nil, err }
	err = g.AddEdge(MilvusIndexer, compose.END)
	if err != nil { return nil, err }

	return g.Compile(ctx, compose.WithGraphName("KnowledgeIndexing"))
}

// 核心加权入库算法
func (k *knowledgeIndex) textToMilvusIndex() func(ctx context.Context, req []*schema.Document) (bool, error) {
	return func(ctx context.Context, req []*schema.Document) (bool, error) {
		var docIDs []string
		var vectors [][]float32
		var contents []string

		for _, doc := range req {
			lines := strings.Split(doc.Content, "\n")
			if len(lines) == 0 { continue }
			title := lines[0]
			if !strings.HasPrefix(title, "#") { continue } // 仅支持一级标题文档段入库
			title = strings.TrimPrefix(title, "# ")
			body := lines[1:]

			// 核心设计：标题权重双倍加权
			temp := []string{title, title}
			temp = append(temp, body...)

			// 每一行单独调用火山引擎 Ark 生成 Embedding
			lineVectors, err := k.embederServer.Embedding(ctx, temp)
			if err != nil { return false, err }

			// 均值向量计算
			avgVector, err := k.embederServer.Average(lineVectors)
			if err != nil { return false, err }

			// 转换成 float32 传入
			var float32Vec []float32
			for _, v := range avgVector { float32Vec = append(float32Vec, float32(v)) }

			docIDs = append(docIDs, doc.ID)
			vectors = append(vectors, float32Vec)
			contents = append(contents, doc.Content)
		}
		if len(docIDs) == 0 { return true, nil }
		err := k.milvusServer.AddVector(ctx, docIDs, vectors, contents)
		return err == nil, err
	}
}
