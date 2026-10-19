// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package admin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/product-api/internal/apperror"
	"example.com/product-api/internal/svc"
	"example.com/product-api/internal/types"
	"github.com/zeromicro/go-zero/core/logx"
)

type UploadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadLogic {
	return &UploadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// allowedExt restricts uploads to common web image formats.
var allowedExt = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".gif":  true,
}

// Upload saves the uploaded image and returns its public URL.
func (l *UploadLogic) Upload(origName string, src io.Reader) (*types.UploadResponse, error) {
	ext := strings.ToLower(filepath.Ext(origName))
	if !allowedExt[ext] {
		return nil, apperror.New(http.StatusBadRequest, "unsupported image type")
	}

	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return nil, apperror.New(http.StatusInternalServerError, "failed to generate filename")
	}
	stored := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), hex.EncodeToString(buf), ext)

	dir := l.svcCtx.Config.Upload.Dir
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	dst, err := os.Create(filepath.Join(dir, stored))
	if err != nil {
		return nil, err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		return nil, err
	}

	base := strings.TrimRight(l.svcCtx.Config.Upload.BaseURL, "/")
	url := base + "/" + stored
	return &types.UploadResponse{Url: url}, nil
}
