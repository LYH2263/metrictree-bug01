package metrictree_test

import (
	"context"
	"testing"
)

func TestBug01_AttachLocalMapAlias(t *testing.T) {
	tr := newTree(t)
	ctx := context.Background()
	local := map[string]float64{"requests": 10}
	if err := tr.Attach(ctx, "/svc/a", "/", local); err != nil {
		t.Fatal(err)
	}
	local["requests"] = 999
	res, err := tr.QuerySubtree(ctx, "/svc/a")
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range res.Nodes {
		if node.Path == "/svc/a" && node.Local["requests"] == 999 {
			t.Fatal("local map alias")
		}
	}
}
