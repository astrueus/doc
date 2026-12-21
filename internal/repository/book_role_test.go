package repository_test

import (
	"context"
	"errors"
	"testing"

	"git.itopcms.com/astrueus/doc/internal/config"
	"git.itopcms.com/astrueus/doc/internal/model"
	"git.itopcms.com/astrueus/doc/internal/repository"
	"github.com/beego/beego/v2/client/orm"
)

func TestBookRepo_FindForRoleId(t *testing.T) {
	_ = setupDocumentTestDB(t)
	repo := repository.NewBookRepo(testOrm)
	ctx := context.Background()

	const bookID, directMember, teamMember, stranger, teamID = 22, 1, 2, 3, 7

	if _, err := testOrm.Insert(&model.Relationship{BookId: bookID, MemberId: directMember, RoleId: config.BookEditor}); err != nil {
		t.Fatalf("insert relationship: %v", err)
	}
	if _, err := testOrm.Insert(&model.TeamRelationship{BookId: bookID, TeamId: teamID}); err != nil {
		t.Fatalf("insert team_relationship: %v", err)
	}
	if _, err := testOrm.Insert(&model.TeamMember{TeamId: teamID, MemberId: teamMember, RoleId: config.BookObserver}); err != nil {
		t.Fatalf("insert team_member: %v", err)
	}

	role, err := repo.FindForRoleId(ctx, bookID, directMember)
	if err != nil || role != config.BookEditor {
		t.Fatalf("直接成员 role=%v err=%v，期望 BookEditor", role, err)
	}

	role, err = repo.FindForRoleId(ctx, bookID, teamMember)
	if err != nil || role != config.BookObserver {
		t.Fatalf("团队成员 role=%v err=%v，期望 BookObserver", role, err)
	}

	if _, err = repo.FindForRoleId(ctx, bookID, stranger); !errors.Is(err, orm.ErrNoRows) {
		t.Fatalf("无角色 err=%v，期望 orm.ErrNoRows", err)
	}
}
