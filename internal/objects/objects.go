// Package objects habla con los buckets S3 registrados.
package objects

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"blobgate/internal/auth"
	"blobgate/internal/domain"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

const (
	partSize    = 8 << 20
	maxPartSize = 64 << 20
	maxParts    = 10000
	// MaxSize es el mayor archivo admitido con la memoria por subida acotada.
	MaxSize = int64(maxPartSize) * maxParts
)

var (
	ErrNotFound = errors.New("file not found")
	ErrRange    = errors.New("invalid range")
	ErrTooLarge = errors.New("file too large")
	ErrBusy     = errors.New("too many simultaneous uploads")
	ErrUpstream = errors.New("storage error")
	ErrBody     = errors.New("upload interrupted")
)

// Buckets da los datos de un bucket registrado.
type Buckets interface {
	Bucket(ctx context.Context, id int64) (domain.Bucket, error)
}

type Service struct {
	store  Buckets
	cipher *auth.Cipher
	http   *http.Client
	slots  atomic.Pointer[chan struct{}]
	bufs   sync.Pool

	mu      sync.Mutex
	clients map[int64]cached

	changed []func(bucketID int64, key string)
}

// OnChange avisa de cada archivo escrito o borrado. Se llama antes de atender
// peticiones, no en marcha.
func (s *Service) OnChange(fn func(bucketID int64, key string)) {
	s.changed = append(s.changed, fn)
}

func (s *Service) notify(bucketID int64, key string) {
	for _, fn := range s.changed {
		fn(bucketID, key)
	}
}

type cached struct {
	version int64
	client  *s3.Client
}

func New(st Buckets, c *auth.Cipher, maxUploads int) *Service {
	s := &Service{
		store: st, cipher: c,
		clients: map[int64]cached{},
		bufs:    sync.Pool{New: func() any { b := make([]byte, partSize); return &b }},
		http: &http.Client{
			Transport: &http.Transport{
				Proxy:                 http.ProxyFromEnvironment,
				DialContext:           (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
				TLSHandshakeTimeout:   10 * time.Second,
				ResponseHeaderTimeout: 60 * time.Second,
				MaxIdleConnsPerHost:   32,
				IdleConnTimeout:       90 * time.Second,
				ForceAttemptHTTP2:     true,
			},
			// Una redirección reenviaría la petición a otro servidor.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	s.SetMaxUploads(maxUploads)
	return s
}

// SetMaxUploads cambia cuántas subidas se atienden a la vez. Las que están en
// curso terminan con el límite anterior.
func (s *Service) SetMaxUploads(n int) {
	if old := s.slots.Load(); old != nil && cap(*old) == n {
		return
	}
	slots := make(chan struct{}, n)
	s.slots.Store(&slots)
}

func (s *Service) client(b domain.Bucket) (*s3.Client, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c, ok := s.clients[b.ID]; ok && c.version == b.Version {
		return c.client, nil
	}
	secret, err := s.cipher.Decrypt(b.Secret)
	if err != nil {
		return nil, err
	}
	c := s3.New(s3.Options{
		Region:                     b.Region,
		BaseEndpoint:               aws.String(b.Endpoint),
		UsePathStyle:               b.PathStyle,
		Credentials:                aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(b.AccessKey, secret, "")),
		HTTPClient:                 s.http,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	})
	s.clients[b.ID] = cached{b.Version, c}
	return c, nil
}

// Forget descarta el cliente de un bucket borrado (SQLite puede reutilizar su id).
func (s *Service) Forget(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.clients, id)
}

func (s *Service) open(ctx context.Context, a domain.App) (*s3.Client, string, error) {
	b, err := s.store.Bucket(ctx, a.BucketID)
	if err != nil {
		return nil, "", err
	}
	c, err := s.client(b)
	return c, b.Bucket, err
}

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	var ae smithy.APIError
	if errors.As(err, &ae) {
		switch ae.ErrorCode() {
		case "NoSuchKey", "NotFound":
			return ErrNotFound
		case "InvalidRange":
			return ErrRange
		}
	}
	return fmt.Errorf("%w: %w", ErrUpstream, err)
}
