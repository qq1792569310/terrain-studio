package observe

import (
	"encoding/json"
	"net/http"
	"testing"

	"terrainstudiokaijuv3/internal/editdoc"
)

type r2PathingController struct {
	*fakeController
	malformed string
}

func (f *r2PathingController) ReadPathing(id string, revision uint64, rect [4]int) (editdoc.PathingView, error) {
	v, err := f.fakeController.ReadPathing(id, revision, rect)
	if err != nil {
		return v, err
	}
	switch f.malformed {
	case "identity":
		v.DocID = "other"
	case "revision":
		v.Revision++
	case "shape":
		v.Rect[0]++
	case "dimensions":
		v.Width = rect[2]
	case "count":
		v.Cells = v.Cells[:len(v.Cells)-1]
	case "encoding":
		v.Cells[0] = 0x10
	}
	return v, nil
}

func TestR2PathingHTTP(t *testing.T) {
	s, f := testServer(t)
	url := "/v1/pathing?docId=doc-1&revision=2&x0=0&y0=0&x1=63&y1=63"
	w := call(s, http.MethodGet, url, nil)
	var view editdoc.PathingView
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &view) != nil || len(view.Cells) != 4096 || view.DocID != "doc-1" || view.Revision != 2 || view.Rect != ([4]int{0, 0, 63, 63}) {
		t.Fatal("selector3有界闭矩形读取失败", w.Code, w.Body)
	}
	for _, v := range []struct {
		query  string
		status int
	}{
		{"docId=old&revision=2&x0=0&y0=0&x1=0&y1=0", 409},
		{"docId=doc-1&revision=1&x0=0&y0=0&x1=0&y1=0", 409},
		{"docId=doc-1&revision=0&x0=0&y0=0&x1=0&y1=0", 400},
		{"docId=doc-1&revision=2&x0=0&y0=0&x1=64&y1=63", 400},
		{"docId=doc-1&revision=2&x0=0&y0=0&x1=9223372036854775807&y1=1", 400},
		{"docId=doc-1&revision=2&x0=-1&y0=0&x1=0&y1=0", 400},
		{"docId=doc-1&revision=2&x0=1&y0=0&x1=0&y1=0", 400},
		{"docId=doc-1&revision=2&x0=0&y0=0&x1=0&y1=0&selector=7", 400},
		{"docId=doc-1&revision=2&x0=0&y0=0&x1=0&y1=0&x1=1", 400},
	} {
		if got := call(s, "GET", "/v1/pathing?"+v.query, nil); got.Code != v.status {
			t.Fatalf("%s got=%d want=%d", v.query, got.Code, v.status)
		}
	}
	if got := call(s, "POST", url, nil); got.Code != 405 {
		t.Fatal("寻路规则不应有写入口")
	}
	for _, malformed := range []string{"identity", "revision", "shape", "dimensions", "count", "encoding"} {
		s.controller = &r2PathingController{f, malformed}
		if got := call(s, "GET", url, nil); got.Code != 409 {
			t.Fatalf("上游%s错误被冒充成功：%d", malformed, got.Code)
		}
	}
	if len(f.commands) != 0 {
		t.Fatal("读取错误触发作者命令")
	}
}
