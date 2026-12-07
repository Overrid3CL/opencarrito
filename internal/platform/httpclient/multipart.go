package httpclient

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"strings"
)

// MultipartField represents a single text field in a multipart payload.
// Multiple fields can share a name (e.g. SimpleAPI repeats the "files"
// key when sending multiple DTE XML files).
type MultipartField struct {
	Name  string
	Value string
}

// MultipartFile represents a file part. Filename is required; ContentType
// defaults to application/octet-stream.
type MultipartFile struct {
	Name        string
	Filename    string
	ContentType string
	Content     []byte
}

// MultipartRequest is a builder for multipart/form-data requests. It
// preserves the order fields are appended to make tests deterministic.
type MultipartRequest struct {
	fields []MultipartField
	files  []MultipartFile
}

// AddField adds a text field. Multiple fields with the same name are
// allowed.
func (m *MultipartRequest) AddField(name, value string) *MultipartRequest {
	m.fields = append(m.fields, MultipartField{Name: name, Value: value})
	return m
}

// AddFile adds a file part.
func (m *MultipartRequest) AddFile(name, filename, contentType string, data []byte) *MultipartRequest {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	m.files = append(m.files, MultipartFile{
		Name:        name,
		Filename:    filename,
		ContentType: contentType,
		Content:     data,
	})
	return m
}

// Encode renders the multipart payload to a byte buffer and returns the
// content-type header (which embeds the boundary). Tests can compare the
// content-type to verify format.
func (m *MultipartRequest) Encode() ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, f := range m.fields {
		if err := w.WriteField(f.Name, f.Value); err != nil {
			return nil, "", fmt.Errorf("httpclient: write field %q: %w", f.Name, err)
		}
	}
	for _, file := range m.files {
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", fmt.Sprintf(
			`form-data; name=%q; filename=%q`,
			escapeQuotes(file.Name), escapeQuotes(file.Filename),
		))
		header.Set("Content-Type", file.ContentType)
		part, err := w.CreatePart(header)
		if err != nil {
			return nil, "", fmt.Errorf("httpclient: create part %q: %w", file.Name, err)
		}
		if _, err := part.Write(file.Content); err != nil {
			return nil, "", fmt.Errorf("httpclient: write part %q: %w", file.Name, err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", fmt.Errorf("httpclient: close multipart: %w", err)
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

// DoMultipart sends a multipart/form-data POST and reads the entire body.
// Status >= 400 returns *Error with the raw body preserved.
func (c *Client) DoMultipart(ctx context.Context, path string, mr *MultipartRequest) ([]byte, *Error, error) {
	body, contentType, err := mr.Encode()
	if err != nil {
		return nil, nil, err
	}
	factory := func() (io.Reader, string, error) {
		return bytes.NewReader(body), contentType, nil
	}
	data, _, err := c.DoBytes(ctx, Request{Method: "POST", Path: path, BodyFactory: factory})
	if err != nil {
		var hErr *Error
		if errorsAs(err, &hErr) {
			return data, hErr, nil
		}
		return nil, nil, err
	}
	return data, nil, nil
}

// EncodeFormURL produces application/x-www-form-urlencoded body bytes.
func EncodeFormURL(values url.Values) []byte {
	return []byte(values.Encode())
}

func escapeQuotes(s string) string {
	return strings.NewReplacer("\\", "\\\\", `"`, "\\\"").Replace(s)
}

func errorsAs(err error, target **Error) bool {
	for err != nil {
		if e, ok := err.(*Error); ok {
			*target = e
			return true
		}
		type unwrapper interface{ Unwrap() error }
		u, ok := err.(unwrapper)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}
