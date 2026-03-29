package input

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

func TestResolveHTTPBodyFormURLEncoded(t *testing.T) {
	cmd := domain.HTTPCommand{
		Form: domain.HTTPForm{
			Enabled: true,
			Fields: []domain.HTTPFormField{
				{Name: "name", Value: "hgx"},
				{Name: "role", Value: "cli"},
			},
		},
	}

	body, err := ResolveHTTPBody(cmd, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("ResolveHTTPBody returned error: %v", err)
	}
	if body.ContentType != "application/x-www-form-urlencoded" {
		t.Fatalf("ContentType = %q, want application/x-www-form-urlencoded", body.ContentType)
	}

	values, err := url.ParseQuery(string(body.Bytes))
	if err != nil {
		t.Fatalf("ParseQuery returned error: %v", err)
	}
	if values.Get("name") != "hgx" || values.Get("role") != "cli" {
		t.Fatalf("form body = %q, want name/role fields", string(body.Bytes))
	}
}

func TestResolveHTTPBodyFormMultipart(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "payload.txt")
	if err := os.WriteFile(filePath, []byte("hello from file"), 0o600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	cmd := domain.HTTPCommand{
		Form: domain.HTTPForm{
			Enabled: true,
			Fields: []domain.HTTPFormField{
				{Name: "note", Value: "hi"},
			},
			Files: []domain.HTTPFormFile{
				{Name: "upload", Path: filePath},
			},
		},
	}

	body, err := ResolveHTTPBody(cmd, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("ResolveHTTPBody returned error: %v", err)
	}
	mediaType, params, err := mime.ParseMediaType(body.ContentType)
	if err != nil {
		t.Fatalf("ParseMediaType returned error: %v", err)
	}
	if mediaType != "multipart/form-data" {
		t.Fatalf("mediaType = %q, want multipart/form-data", mediaType)
	}

	reader := multipart.NewReader(bytes.NewReader(body.Bytes), params["boundary"])

	part, err := reader.NextPart()
	if err != nil {
		t.Fatalf("NextPart(field) returned error: %v", err)
	}
	if part.FormName() != "note" {
		t.Fatalf("field part name = %q, want note", part.FormName())
	}
	fieldValue, err := io.ReadAll(part)
	if err != nil {
		t.Fatalf("ReadAll(field) returned error: %v", err)
	}
	if string(fieldValue) != "hi" {
		t.Fatalf("field value = %q, want hi", string(fieldValue))
	}

	part, err = reader.NextPart()
	if err != nil {
		t.Fatalf("NextPart(file) returned error: %v", err)
	}
	if part.FormName() != "upload" {
		t.Fatalf("file part name = %q, want upload", part.FormName())
	}
	if part.FileName() != "payload.txt" {
		t.Fatalf("file part filename = %q, want payload.txt", part.FileName())
	}
	fileValue, err := io.ReadAll(part)
	if err != nil {
		t.Fatalf("ReadAll(file) returned error: %v", err)
	}
	if string(fileValue) != "hello from file" {
		t.Fatalf("file value = %q, want file contents", string(fileValue))
	}
}

func TestResolveHTTPBodyFormRawFile(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "form.txt")
	if err := os.WriteFile(filePath, []byte("name=hgx&role=cli"), 0o600); err != nil {
		t.Fatalf("WriteFile returned error: %v", err)
	}

	cmd := domain.HTTPCommand{
		Body: domain.BodyInput{
			Kind:  domain.BodyInputFile,
			Value: filePath,
		},
		Form: domain.HTTPForm{
			Enabled: true,
		},
	}

	body, err := ResolveHTTPBody(cmd, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("ResolveHTTPBody returned error: %v", err)
	}
	if body.ContentType != "application/x-www-form-urlencoded" {
		t.Fatalf("ContentType = %q, want application/x-www-form-urlencoded", body.ContentType)
	}
	if string(body.Bytes) != "name=hgx&role=cli" {
		t.Fatalf("body = %q, want raw form payload from file", string(body.Bytes))
	}
}

func TestResolveHTTPBodyFormFileReadError(t *testing.T) {
	cmd := domain.HTTPCommand{
		Form: domain.HTTPForm{
			Enabled: true,
			Files: []domain.HTTPFormFile{
				{Name: "upload", Path: filepath.Join(t.TempDir(), "missing.txt")},
			},
		},
	}

	_, err := ResolveHTTPBody(cmd, bytes.NewReader(nil))
	if err == nil {
		t.Fatal("ResolveHTTPBody succeeded, want error")
	}
	if problem.KindOf(err) != problem.KindInput {
		t.Fatalf("KindOf(err) = %q, want %q", problem.KindOf(err), problem.KindInput)
	}
}
