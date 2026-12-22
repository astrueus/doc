package mcp

import (
	"git.itopcms.com/astrueus/doc/internal/repository"
	"github.com/beego/beego/v2/client/orm"
)

func documentRepo() repository.DocumentRepo {
	return repository.NewDocumentRepo(orm.NewOrm())
}

func bookRepo() repository.BookRepo {
	return repository.NewBookRepo(orm.NewOrm())
}

func attachmentRepo() repository.AttachmentRepo {
	return repository.NewAttachmentRepo(orm.NewOrm())
}

func memberRepo() repository.MemberRepo {
	return repository.NewMemberRepo(orm.NewOrm())
}
