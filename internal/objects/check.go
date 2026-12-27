package objects

import (
	"context"
	"fmt"
	"strings"
	"time"

	"blobgate/internal/auth"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Test comprueba listar, escribir y borrar en un bucket registrado.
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
		return fmt.Errorf("list: %w", err)
	}
	key := ".blobgate/test-" + auth.RandomString()
	if _, err := c.PutObject(ctx, &s3.PutObjectInput{Bucket: &b.Bucket, Key: &key, Body: strings.NewReader("ok")}); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if _, err := c.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &b.Bucket, Key: &key}); err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	return nil
}
