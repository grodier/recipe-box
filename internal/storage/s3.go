package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
)

// S3 keeps files in a bucket on any S3-compatible service.
type S3 struct {
	// Endpoint is the service's address, without the bucket:
	// "https://<account>.r2.cloudflarestorage.com" for R2 or
	// "https://s3.us-east-1.amazonaws.com" for AWS.
	Endpoint string
	// Region is "auto" for R2.
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
}

var s3Client = &http.Client{
	Timeout: 30 * time.Second,
	// Why: following a redirect turns a PUT or DELETE into a GET, which would
	// succeed with nothing saved or deleted.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Put saves data under key, replacing what was there.
func (s S3) Put(ctx context.Context, key string, data []byte) error {
	_, err := s.do(ctx, http.MethodPut, key, data)
	return err
}

// Get returns what was saved under key. The error is fs.ErrNotExist if nothing
// was.
func (s S3) Get(ctx context.Context, key string) ([]byte, error) {
	return s.do(ctx, http.MethodGet, key, nil)
}

// Delete removes what was saved under key. It isn't an error if nothing was,
// so a delete that failed halfway can be run again.
func (s S3) Delete(ctx context.Context, key string) error {
	_, err := s.do(ctx, http.MethodDelete, key, nil)
	return err
}

func (s S3) do(ctx context.Context, method, key string, data []byte) ([]byte, error) {
	if err := checkKey(key); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, s.Endpoint+"/"+s.Bucket+"/"+key, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, key, err)
	}
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	req.Header.Set("X-Amz-Content-Sha256", hash)
	credentials := aws.Credentials{AccessKeyID: s.AccessKeyID, SecretAccessKey: s.SecretAccessKey}
	if err := v4.NewSigner().SignHTTP(ctx, credentials, req, hash, "s3", s.Region, time.Now()); err != nil {
		return nil, fmt.Errorf("%s %s: sign: %w", method, key, err)
	}

	resp, err := s3Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, key, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, key, err)
	}
	if resp.StatusCode/100 == 2 {
		return body, nil
	}

	var reason struct{ Code, Message string }
	// Why: an error with no XML body, as from a proxy, still has its status.
	_ = xml.Unmarshal(body, &reason)
	if reason.Code == "NoSuchKey" {
		return nil, fmt.Errorf("%s %s: %w", method, key, fs.ErrNotExist)
	}
	return nil, fmt.Errorf("%s %s: %s %s %s", method, key, resp.Status, reason.Code, reason.Message)
}
