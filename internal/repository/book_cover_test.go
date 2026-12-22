package repository_test

import (
	"context"
	"testing"

	"git.itopcms.com/astrueus/doc/internal/model"
	"git.itopcms.com/astrueus/doc/internal/repository"
)

func TestBookRepo_CountOtherByCover(t *testing.T) {
	_ = setupDocumentTestDB(t)
	repo := repository.NewBookRepo(testOrm)
	ctx := context.Background()

	shared := "/uploads/202612/cover_a_small.png"
	for i, b := range []*model.Book{
		{BookName: "原项目", Identify: "origin", Cover: shared},
		{BookName: "副本", Identify: "origin-copy", Cover: shared},
		{BookName: "无关", Identify: "other", Cover: "/uploads/202612/cover_b_small.png"},
	} {
		if _, err := testOrm.Insert(b); err != nil {
			t.Fatalf("insert book %d: %v", i, err)
		}
	}
	origin, err := repo.FindByIdentify(ctx, "origin")
	if err != nil {
		t.Fatalf("find origin: %v", err)
	}
	other, err := repo.FindByIdentify(ctx, "other")
	if err != nil {
		t.Fatalf("find other: %v", err)
	}

	if n, err := repo.CountOtherByCover(ctx, shared, origin.BookId); err != nil || n != 1 {
		t.Fatalf("共用封面 n=%d err=%v，期望 1", n, err)
	}
	if n, err := repo.CountOtherByCover(ctx, other.Cover, other.BookId); err != nil || n != 0 {
		t.Fatalf("独占封面 n=%d err=%v，期望 0", n, err)
	}
	if _, err := repo.CountOtherByCover(ctx, "", origin.BookId); err == nil {
		t.Fatal("空封面应返回错误")
	}
}
