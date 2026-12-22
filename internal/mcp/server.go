package mcp

import (
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func newServer() *sdkmcp.Server {
	srv := sdkmcp.NewServer(&sdkmcp.Implementation{Name: "doc-mcp", Version: "1.0.0"}, nil)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "search_document",
		Description: "Search documents by keyword; returns brief items with book_identify/doc_identify.",
	}, handleSearchDocument)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "get_document",
		Description: "Get a document by document_id or book_identify+doc_identify. Optional max_chars truncation.",
	}, handleGetDocument)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "list_books",
		Description: "List books accessible to the current member.",
	}, handleListBooks)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "list_document_tree",
		Description: "List document tree nodes for a book.",
	}, handleListDocumentTree)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "create_document",
		Description: "Create a document, or update when if_exists=update. Optional auto_release. Requires BookEditor or higher.",
	}, handleCreateDocument)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "update_document_content",
		Description: "Overwrite document Markdown with optimistic locking via expect_version.",
	}, handleUpdateDocumentContent)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "append_document_content",
		Description: "Append Markdown with optimistic locking via expect_version; optional auto_release.",
	}, handleAppendDocumentContent)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "update_document_meta",
		Description: "Update document title/identify/order_sort/parent_id.",
	}, handleUpdateDocumentMeta)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "release_document",
		Description: "Release Markdown to HTML for one document or an entire book.",
	}, handleReleaseDocument)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "delete_document",
		Description: "Delete a document tree. Requires confirm=true; writes a history snapshot first.",
	}, handleDeleteDocument)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "create_book",
		Description: "Create an empty book; caller becomes founder. Set cover via upload_asset; members stay on Web.",
	}, handleCreateBook)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "update_book",
		Description: "Update book title/description/private. Founder/admin for meta; founder-only for private.",
	}, handleUpdateBook)

	sdkmcp.AddTool(srv, &sdkmcp.Tool{
		Name:        "upload_asset",
		Description: "Save a document image (purpose=document) or book cover (purpose=cover) from a public URL or base64 (png/jpeg/gif, max 2MB). Returns a site URL; does not edit Markdown, write the returned url into the document yourself. Document images need BookEditor or higher; cover needs BookAdmin or founder. Covers are rendered to 350x460: fit=contain (default) keeps the whole image with padding, fit=cover center-crops to fill.",
	}, handleUploadAsset)

	return srv
}
