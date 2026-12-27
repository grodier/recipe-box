package storage_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grodier/recipe-box/internal/storage"
	"github.com/grodier/recipe-box/internal/tid"
)

type store interface {
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

func TestFolder(t *testing.T) {
	testStore(t, storage.Folder{Dir: filepath.Join(t.TempDir(), "photos")})
}

func TestS3(t *testing.T) {
	testStore(t, testS3(t))
}

func testStore(t *testing.T, s store) {
	ctx := t.Context()
	prefix := "test-" + string(tid.New()) + "/"
	key, other := prefix+"photo.jpg", prefix+"other/photo.jpg"
	t.Cleanup(func() {
		for _, k := range []string{key, other} {
			if err := s.Delete(context.Background(), k); err != nil {
				t.Errorf("Delete %s: %v", k, err)
			}
		}
	})

	if err := s.Delete(ctx, key); err != nil {
		t.Errorf("Delete before anything is saved: %v", err)
	}
	if _, err := s.Get(ctx, key); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Get before anything is saved: %v, want fs.ErrNotExist", err)
	}

	put := func(key, data string) {
		t.Helper()
		if err := s.Put(ctx, key, []byte(data)); err != nil {
			t.Fatalf("Put %s: %v", key, err)
		}
	}
	check := func(key, want string) {
		t.Helper()
		if got, err := s.Get(ctx, key); err != nil || string(got) != want {
			t.Errorf("Get %s = %q, %v; want %q", key, got, err, want)
		}
	}
	photo := "\xff\xd8\xff" + strings.Repeat("\x00\r\n\xfe", 500_000)
	put(key, "first")
	put(key, photo)
	put(other, "")
	check(key, photo)
	check(other, "")

	for range 2 {
		if err := s.Delete(ctx, key); err != nil {
			t.Errorf("Delete: %v", err)
		}
		if _, err := s.Get(ctx, key); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Get after Delete: %v, want fs.ErrNotExist", err)
		}
	}
	check(other, "")
}

func TestKeysStayInside(t *testing.T) {
	reached := false
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer server.Close()

	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.jpg")
	if err := os.WriteFile(secret, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(outside, "photos")

	stores := map[string]store{
		"folder": storage.Folder{Dir: dir},
		"S3":     storage.S3{Endpoint: server.URL, Region: "auto", Bucket: "photos", AccessKeyID: "id", SecretAccessKey: "secret"},
	}
	keys := []string{"", ".", "..", "../secret.jpg", "a/../../secret.jpg", "a/./b", "/secret.jpg", secret, "a//b", "a/", "a\\b", "a b", "a?b", "a%2fb", "a\n", "a\x00", "A"}
	for name, s := range stores {
		for _, key := range keys {
			if err := s.Put(t.Context(), key, []byte("overwritten")); err == nil {
				t.Errorf("%s: Put %q succeeded", name, key)
			}
			if _, err := s.Get(t.Context(), key); err == nil || errors.Is(err, fs.ErrNotExist) {
				t.Errorf("%s: Get %q = %v, want it refused", name, key, err)
			}
			if err := s.Delete(t.Context(), key); err == nil {
				t.Errorf("%s: Delete %q succeeded", name, key)
			}
		}
	}
	if reached {
		t.Error("a refused key still sent a request")
	}
	if got, err := os.ReadFile(secret); err != nil || !bytes.Equal(got, []byte("secret")) {
		t.Errorf("the file outside the folder is now %q, %v", got, err)
	}
}

func TestS3RedirectsAreErrors(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/login", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("log in")) })
	for _, status := range []int{http.StatusMovedPermanently, http.StatusFound, http.StatusTemporaryRedirect} {
		mux.Handle(fmt.Sprintf("/bucket-%d/", status), http.RedirectHandler("/login", status))
	}
	server := httptest.NewServer(mux)
	defer server.Close()

	for _, bucket := range []string{"bucket-301", "bucket-302", "bucket-307"} {
		s := storage.S3{Endpoint: server.URL, Region: "auto", Bucket: bucket, AccessKeyID: "id", SecretAccessKey: "secret"}
		if err := s.Put(t.Context(), "photo.jpg", []byte("photo")); err == nil {
			t.Errorf("%s: Put succeeded, but nothing was stored", bucket)
		}
		if got, err := s.Get(t.Context(), "photo.jpg"); err == nil {
			t.Errorf("%s: Get = %q, want an error", bucket, got)
		}
		if err := s.Delete(t.Context(), "photo.jpg"); err == nil {
			t.Errorf("%s: Delete succeeded, but nothing was deleted", bucket)
		}
	}
}

func TestS3SettingsErrorsAreNotMissingFiles(t *testing.T) {
	good := testS3(t)
	wrongSecret, wrongBucket := good, good
	wrongSecret.SecretAccessKey = "wrong"
	wrongBucket.Bucket = "no-such-bucket"

	for name, s := range map[string]storage.S3{"wrong secret": wrongSecret, "wrong bucket": wrongBucket} {
		t.Run(name, func(t *testing.T) {
			if err := s.Put(t.Context(), "photo.jpg", nil); err == nil {
				t.Error("Put succeeded")
			}
			if _, err := s.Get(t.Context(), "photo.jpg"); err == nil || errors.Is(err, fs.ErrNotExist) {
				t.Errorf("Get: %v, want an error that isn't fs.ErrNotExist", err)
			}
			if err := s.Delete(t.Context(), "photo.jpg"); err == nil {
				t.Error("Delete succeeded")
			}
		})
	}
}

// Why: like psqltest.DSN, it fails in CI rather than skip, so the test can't
// silently stop running.
func testS3(t *testing.T) storage.S3 {
	t.Helper()
	setting := os.Getenv("RECIPEBOX_TEST_S3_URL")
	if setting == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("RECIPEBOX_TEST_S3_URL must be set in CI")
		}
		t.Skip("RECIPEBOX_TEST_S3_URL not set; skipping S3 test")
	}
	u, err := url.Parse(setting)
	if err != nil {
		t.Fatalf("parse RECIPEBOX_TEST_S3_URL: %v", err)
	}
	secret, _ := u.User.Password()
	return storage.S3{
		Endpoint:        u.Scheme + "://" + u.Host,
		Region:          "us-east-1",
		Bucket:          strings.Trim(u.Path, "/"),
		AccessKeyID:     u.User.Username(),
		SecretAccessKey: secret,
	}
}
