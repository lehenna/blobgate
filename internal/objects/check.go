package objects

import (
	"context"
	"strings"
	"time"

	"blobgate/internal/auth"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// CheckError says which step of a connection test failed.
type CheckError struct {
	Step string
	Err  error
}

func (e CheckError) Error() string { return e.Step + ": " + e.Err.Error() }
func (e CheckError) Unwrap() error { return e.Err }

// Test checks listing, writing and deleting in a registered bucket.
func (s *Service) Test(ctx context.Context, id int64) error {
	b, err := s.store.Bucket(ctx, id)
	if err != nil {
		return err
	}
	c, err := s.client(b)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if _, err := c.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: &b.Bucket, MaxKeys: aws.Int32(1)}); err != nil {
		return CheckError{"list", err}
	}
	key := ".blobgate/test-" + auth.RandomString()
	if _, err := c.PutObject(ctx, &s3.PutObjectInput{Bucket: &b.Bucket, Key: &key, Body: strings.NewReader("ok")}); err != nil {
		return CheckError{"write", err}
	}
	if _, err := c.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &b.Bucket, Key: &key}); err != nil {
		return CheckError{"delete", err}
	}
	return nil
}
