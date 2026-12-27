package objects

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"blobgate/internal/access"
	"blobgate/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func (s *Service) Delete(ctx context.Context, a domain.App, path string) error {
	key, err := access.Key(a.Prefix, path)
	if err != nil {
		return err
	}
	c, bucket, err := s.open(ctx, a)
	if err != nil {
		return err
	}
	defer s.notify(a.BucketID, key)
	_, err = c.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &bucket, Key: &key})
	return mapErr(err)
}

// fill lee hasta llenar buf. last indica que el cuerpo terminó limpiamente; un
// corte de conexión llega como error y nunca se confunde con el final.
func fill(r io.Reader, buf []byte) (n int, last bool, err error) {
	for n < len(buf) {
		m, err := r.Read(buf[n:])
		n += m
		if err == io.EOF {
			return n, true, nil
		}
		if err != nil {
			return n, false, fmt.Errorf("%w: %w", ErrBody, err)
		}
	}
	return n, false, nil
}

// Put guarda un archivo. size puede ser -1 si se desconoce. Cada subida usa un
// único búfer, así que la memoria no depende del tamaño del archivo.
func (s *Service) Put(ctx context.Context, a domain.App, path, contentType string, body io.Reader, size int64) error {
	key, err := access.Key(a.Prefix, path)
	if err != nil {
		return err
	}
	if size > MaxSize {
		return ErrTooLarge
	}
	c, bucket, err := s.open(ctx, a)
	if err != nil {
		return err
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	wait := time.NewTimer(20 * time.Second)
	defer wait.Stop()
	slots := *s.slots.Load()
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	case <-wait.C:
		return ErrBusy
	case <-ctx.Done():
		return ctx.Err()
	}

	var buf []byte
	switch {
	case size >= 0 && size < partSize:
		buf = make([]byte, size+1) // +1 para que fill vea el final del cuerpo
	case size > partSize*maxParts:
		buf = make([]byte, (size+maxParts-1)/maxParts)
	default:
		p := s.bufs.Get().(*[]byte)
		defer s.bufs.Put(p)
		buf = *p
	}
	defer s.notify(a.BucketID, key)
	n, last, err := fill(body, buf)
	if err != nil {
		return err
	}
	if last {
		_, err := c.PutObject(ctx, &s3.PutObjectInput{Bucket: &bucket, Key: &key, ContentType: &contentType,
			Body: bytes.NewReader(buf[:n]), ContentLength: aws.Int64(int64(n))})
		return mapErr(err)
	}
	return multipart(ctx, c, bucket, key, contentType, body, buf)
}

// multipart sube buf (ya lleno) y el resto de body por partes consecutivas.
func multipart(ctx context.Context, c *s3.Client, bucket, key, contentType string, body io.Reader, buf []byte) (err error) {
	up, err := c.CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{Bucket: &bucket, Key: &key, ContentType: &contentType})
	if err != nil {
		return mapErr(err)
	}
	defer func() {
		if err != nil { // sin esto, las partes sueltas seguirían ocupando espacio
			ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
			defer cancel()
			_, _ = c.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{Bucket: &bucket, Key: &key, UploadId: up.UploadId})
		}
	}()
	var parts []types.CompletedPart
	n, last := len(buf), false
	for num := int32(1); n > 0; num++ {
		if num > maxParts {
			return ErrTooLarge
		}
		r, err := c.UploadPart(ctx, &s3.UploadPartInput{Bucket: &bucket, Key: &key, UploadId: up.UploadId, PartNumber: aws.Int32(num),
			Body: bytes.NewReader(buf[:n]), ContentLength: aws.Int64(int64(n))})
		if err != nil {
			return mapErr(err)
		}
		parts = append(parts, types.CompletedPart{ETag: r.ETag, PartNumber: aws.Int32(num)})
		if last {
			break
		}
		if n, last, err = fill(body, buf); err != nil {
			return err
		}
	}
	_, err = c.CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{Bucket: &bucket, Key: &key, UploadId: up.UploadId,
		MultipartUpload: &types.CompletedMultipartUpload{Parts: parts}})
	return mapErr(err)
}
