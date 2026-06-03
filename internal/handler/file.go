package handler

import (
	"io"
	"os"
	"path/filepath"

	"github.com/cloudwego/eino/components/document"
	"github.com/cloudwego/eino/compose"
	"github.com/gin-gonic/gin"
)

type FileHandler struct {
	uploadPath string
	indexer    compose.Runnable[document.Source, bool]
}

func NewFileHandler(path string, indexer compose.Runnable[document.Source, bool]) *FileHandler {
	return &FileHandler{uploadPath: path, indexer: indexer}
}

func (h *FileHandler) Upload() gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(400, gin.H{"message": "no file provided"})
			return
		}

		filePath := filepath.Join(h.uploadPath, file.Filename)
		_ = os.MkdirAll(h.uploadPath, 0750)
		out, _ := os.Create(filePath)
		src, _ := file.Open()
		defer src.Close()
		_, _ = io.Copy(out, src)
		_ = out.Close()

		// 触发 RAG 索引构建管道，若报错则物理删除本地文件进行事务回滚
		_, err = h.indexer.Invoke(c.Request.Context(), document.Source{URI: filePath})
		if err != nil {
			_ = os.Remove(filePath)
			c.JSON(500, gin.H{"message": "RAG index failed: " + err.Error()})
			return
		}
		c.JSON(200, gin.H{"message": "success"})
	}
}
