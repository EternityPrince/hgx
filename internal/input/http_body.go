package input

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"
	"os"
	"path/filepath"

	"github.com/EternityPrince/hgx/internal/domain"
	"github.com/EternityPrince/hgx/internal/problem"
)

type HTTPBody struct {
	Bytes       []byte
	ContentType string
}

func ResolveHTTPBody(cmd domain.HTTPCommand, stdin io.Reader) (HTTPBody, error) {
	if !cmd.Form.Enabled {
		body, err := ResolveBody(cmd.Body, stdin)
		if err != nil {
			return HTTPBody{}, err
		}

		return HTTPBody{Bytes: body}, nil
	}

	if len(cmd.Form.Fields) > 0 || len(cmd.Form.Files) > 0 {
		return buildFormBody(cmd.Form)
	}

	body, err := ResolveBody(cmd.Body, stdin)
	if err != nil {
		return HTTPBody{}, err
	}

	if len(body) == 0 {
		return HTTPBody{}, nil
	}

	return HTTPBody{
		Bytes:       body,
		ContentType: "application/x-www-form-urlencoded",
	}, nil
}

func buildFormBody(form domain.HTTPForm) (HTTPBody, error) {
	if len(form.Files) == 0 {
		values := make(url.Values, len(form.Fields))
		for _, field := range form.Fields {
			values.Add(field.Name, field.Value)
		}

		return HTTPBody{
			Bytes:       []byte(values.Encode()),
			ContentType: "application/x-www-form-urlencoded",
		}, nil
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	for _, field := range form.Fields {
		if err := writer.WriteField(field.Name, field.Value); err != nil {
			return HTTPBody{}, problem.RequestBuild("could not build multipart form body", err)
		}
	}

	for _, file := range form.Files {
		data, err := os.ReadFile(file.Path)
		if err != nil {
			return HTTPBody{}, problem.Input(fmt.Sprintf("could not read form file %q: %v", file.Path, err))
		}

		part, err := writer.CreateFormFile(file.Name, filepath.Base(file.Path))
		if err != nil {
			return HTTPBody{}, problem.RequestBuild("could not build multipart form body", err)
		}

		if _, err := part.Write(data); err != nil {
			return HTTPBody{}, problem.RequestBuild("could not build multipart form body", err)
		}
	}

	if err := writer.Close(); err != nil {
		return HTTPBody{}, problem.RequestBuild("could not finalize multipart form body", err)
	}

	return HTTPBody{
		Bytes:       body.Bytes(),
		ContentType: writer.FormDataContentType(),
	}, nil
}
