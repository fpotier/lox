package lsp

import (
	"context"

	"github.com/fpotier/lox/pkg/lexer"
	"github.com/fpotier/lox/pkg/loxerror"
	"github.com/fpotier/lox/pkg/parser"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

type Handler struct {
	protocol.Server

	client protocol.Client
}

func NewHandler(
	ctx context.Context,
	server protocol.Server,
	client protocol.Client,
) (Handler, context.Context, error) {
	return Handler{
		Server: server,
		client: client,
	}, ctx, nil
}

func (h Handler) Initialize(
	ctx context.Context,
	params *protocol.InitializeParams,
) (*protocol.InitializeResult, error) {
	return &protocol.InitializeResult{
		Capabilities: protocol.ServerCapabilities{
			TextDocumentSync: protocol.TextDocumentSyncKindFull,
		},
		ServerInfo: protocol.ServerInfo{
			Name:    "glox-lsp",
			Version: protocol.NewOptional("0.1.0"),
		},
	}, nil
}

// FIXME: the errors only contain the line so we send an error that should span the whole line
const errorStart uint32 = 0
const errorEnd uint32 = 9999

func (h Handler) publishDiagnostics(ctx context.Context, uri uri.URI, sourceCode string) error {
	errFormater := loxerror.NewJSONErrorFormatter()
	lexer := lexer.NewLexer(errFormater, sourceCode)
	parser := parser.NewParser(errFormater, lexer.Tokens())
	parser.Parse()
	diagnostic := make([]protocol.Diagnostic, 0)
	for _, err := range errFormater.Errors() {
		diagnostic = append(diagnostic, protocol.Diagnostic{
			Range: protocol.Range{
				Start: protocol.Position{Line: uint32(err.Line() - 1), Character: errorStart},
				End:   protocol.Position{Line: uint32(err.Line() - 1), Character: errorEnd},
			},
			Severity: protocol.DiagnosticSeverityError,
			Message:  protocol.String(err.Message()),
		})
	}
	return h.client.PublishDiagnostics(ctx, &protocol.PublishDiagnosticsParams{
		URI:         uri,
		Diagnostics: diagnostic,
	})
}

func (h Handler) DidOpen(ctx context.Context, params *protocol.DidOpenTextDocumentParams) error {
	return h.publishDiagnostics(ctx, params.TextDocument.URI, params.TextDocument.Text)
}

func (h Handler) DidChange(
	ctx context.Context,
	params *protocol.DidChangeTextDocumentParams,
) error {
	if len(params.ContentChanges) == 0 {
		return nil
	}

	updated := params.ContentChanges[len(params.ContentChanges)-1].(*protocol.TextDocumentContentChangeWholeDocument).Text
	return h.publishDiagnostics(ctx, params.TextDocument.URI, updated)
}
