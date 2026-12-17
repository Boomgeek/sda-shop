package service

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

// fakeFiles จำรูปที่ได้รับไว้ แทน Supabase Storage
type fakeFiles struct {
	names       []string
	contentType string
}

func (f *fakeFiles) SaveImage(_ context.Context, name, contentType string, _ []byte) (string, error) {
	f.names = append(f.names, name)
	f.contentType = contentType
	return "https://files.example.com/" + name, nil
}

var (
	pngBytes  = []byte("\x89PNG\r\n\x1a\n-rest-of-file")
	jpegBytes = []byte("\xff\xd8\xff\xe0-rest-of-file")
	webpBytes = []byte("RIFF\x00\x00\x00\x00WEBPVP8 ")
)

func TestUploadImage(t *testing.T) {
	cases := []struct {
		name     string
		data     []byte
		wantErr  error
		wantType string
		wantExt  string
	}{
		{"png", pngBytes, nil, "image/png", ".png"},
		{"jpeg", jpegBytes, nil, "image/jpeg", ".jpg"},
		{"webp", webpBytes, nil, "image/webp", ".webp"},
		{"exactly 2 MB", append(bytes.Clone(pngBytes), make([]byte, maxImageBytes-len(pngBytes))...), nil, "image/png", ".png"},
		{"over 2 MB", append(bytes.Clone(pngBytes), make([]byte, maxImageBytes)...), ErrImageTooLarge, "", ""},
		{"not an image", []byte("hello"), ErrImageType, "", ""},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), ErrImageType, "", ""},
		{"empty", nil, ErrImageType, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			files := &fakeFiles{}
			url, err := New(Ports{Files: files}).UploadImage(context.Background(), c.data)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("want error %v, got %v", c.wantErr, err)
			}
			if c.wantErr != nil {
				if len(files.names) != 0 {
					t.Fatal("rejected image must not be saved")
				}
				return
			}
			if files.contentType != c.wantType || !strings.HasSuffix(url, c.wantExt) {
				t.Fatalf("want %s %s, got %s %s", c.wantType, c.wantExt, files.contentType, url)
			}
		})
	}
}

func TestUploadImage_NameIsUnique(t *testing.T) {
	files := &fakeFiles{}
	svc := New(Ports{Files: files})
	for range 2 {
		if _, err := svc.UploadImage(context.Background(), pngBytes); err != nil {
			t.Fatal(err)
		}
	}
	if files.names[0] == files.names[1] {
		t.Fatalf("same file uploaded twice must get different names, got %v", files.names)
	}
}
