// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package admin

import (
	"net/http"

	"example.com/product-api/internal/logic/admin"
	"example.com/product-api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// UploadHandler accepts a multipart file upload (field "file") and stores it
// under config.Upload.Dir, returning the publicly reachable URL.
func UploadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		f, fh, err := r.FormFile("file")
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		defer f.Close()

		l := admin.NewUploadLogic(r.Context(), svcCtx)
		resp, err := l.Upload(fh.Filename, f)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
