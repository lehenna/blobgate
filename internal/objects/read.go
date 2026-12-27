package objects

import (
	"context"
	"io"
	"strings"
	"time"

	"blobgate/internal/access"
	"blobgate/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Object struct {
	Path     string    `json:"path"`
	Size     int64     `json:"size"`
	ETag     string    `json:"etag"`
	Modified time.Time `json:"last_modified"`
}

type Listing struct {
	Folders []string `json:"folders"`
	Objects []Object `json:"objects"`
	Next    string   `json:"next_cursor,omitempty"`
}

// List muestra una carpeta de la app. Las rutas devueltas son relativas a la app.
func (s *Service) List(ctx context.Context, a domain.App, folder, cursor string, limit int32, recursive bool) (Listing, error) {
	out := Listing{Folders: []string{}, Objects: []Object{}}
	prefix, err := access.Folder(a.Prefix, folder)
	if err != nil {
		return out, err
	}
	c, bucket, err := s.open(ctx, a)
	if err != nil {
		return out, err
	}
	in := &s3.ListObjectsV2Input{Bucket: &bucket, Prefix: &prefix, MaxKeys: &limit}
	if !recursive {
		in.Delimiter = aws.String("/")
	}
	if cursor != "" {
		in.ContinuationToken = &cursor
	}
	res, err := c.ListObjectsV2(ctx, in)
	if err != nil {
		return out, mapErr(err)
	}
	for _, p := range res.CommonPrefixes {
		if rel, ok := strings.CutPrefix(aws.ToString(p.Prefix), a.Prefix); ok {
			out.Folders = append(out.Folders, rel)
		}
	}
	for _, o := range res.Contents {
		rel, ok := strings.CutPrefix(aws.ToString(o.Key), a.Prefix)
		if !ok || rel == "" || strings.HasSuffix(rel, "/") { // marcadores de carpeta
			continue
		}
		out.Objects = append(out.Objects, Object{rel, aws.ToInt64(o.Size), strings.Trim(aws.ToString(o.ETag), `"`), aws.ToTime(o.LastModified)})
	}
	if aws.ToBool(res.IsTruncated) {
		out.Next = aws.ToString(res.NextContinuationToken)
	}
	return out, nil
}

// File es un archivo abierto o, en Head, solo sus metadatos.
type File struct {
	Body         io.ReadCloser
	Size         int64
	ContentType  string
	ContentRange string
	ETag         string
	Modified     time.Time
}

func (s *Service) Get(ctx context.Context, a domain.App, path, rng string) (*File, error) {
	key, err := access.Key(a.Prefix, path)
	if err != nil {
		return nil, err
	}
	c, bucket, err := s.open(ctx, a)
	if err != nil {
		return nil, err
	}
	in := &s3.GetObjectInput{Bucket: &bucket, Key: &key}
	if rng != "" {
		in.Range = &rng
	}
	r, err := c.GetObject(ctx, in)
	if err != nil {
		return nil, mapErr(err)
	}
	return &File{r.Body, aws.ToInt64(r.ContentLength), aws.ToString(r.ContentType), aws.ToString(r.ContentRange), aws.ToString(r.ETag), aws.ToTime(r.LastModified)}, nil
}

func (s *Service) Head(ctx context.Context, a domain.App, path string) (*File, error) {
	key, err := access.Key(a.Prefix, path)
	if err != nil {
		return nil, err
	}
	c, bucket, err := s.open(ctx, a)
	if err != nil {
		return nil, err
	}
	r, err := c.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &bucket, Key: &key})
	if err != nil {
		return nil, mapErr(err)
	}
	return &File{nil, aws.ToInt64(r.ContentLength), aws.ToString(r.ContentType), "", aws.ToString(r.ETag), aws.ToTime(r.LastModified)}, nil
}
