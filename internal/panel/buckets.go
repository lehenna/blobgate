package panel

import (
	"context"
	"errors"
	"net/http"

	"blobgate/internal/auth"
	"blobgate/internal/domain"
	"blobgate/internal/httpx"
	"blobgate/internal/objects"
)

type bucketStore interface {
	Buckets(ctx context.Context) ([]domain.Bucket, error)
	CreateBucket(ctx context.Context, b domain.Bucket) error
	SetBucketCredentials(ctx context.Context, id int64, accessKey string, secret []byte) error
	DeleteBucket(ctx context.Context, id int64) error
}

type bucketStorage interface {
	Test(ctx context.Context, id int64) error
	Forget(id int64)
}

type buckets struct {
	store   bucketStore
	storage bucketStorage
	cipher  *auth.Cipher
}

type bucketJSON struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Endpoint  string `json:"endpoint"`
	Region    string `json:"region"`
	Bucket    string `json:"bucket"`
	PathStyle bool   `json:"pathStyle"`
	AccessKey string `json:"accessKey"`
	Apps      int    `json:"apps"`
}

func (h *buckets) routes(r router) {
	r.admin("GET /api/buckets", h.list)
	r.admin("POST /api/buckets", h.create)
	r.admin("POST /api/buckets/{id}/test", h.test)
	r.admin("PUT /api/buckets/{id}/credentials", h.credentials)
	r.admin("DELETE /api/buckets/{id}", h.delete)
}

func (h *buckets) list(w http.ResponseWriter, r *http.Request, _ domain.User) {
	list, err := h.store.Buckets(r.Context())
	// Without the secret key: it never leaves the server.
	respond(w, mapSlice(list, func(b domain.Bucket) bucketJSON {
		return bucketJSON{b.ID, b.Name, b.Endpoint, b.Region, b.Bucket, b.PathStyle, b.AccessKey, b.Apps}
	}), err)
}

func (h *buckets) encrypt(secret string) []byte {
	if secret == "" {
		return nil
	}
	return h.cipher.Encrypt(secret)
}

func (h *buckets) create(w http.ResponseWriter, r *http.Request, by domain.User) {
	var in struct {
		Name, Endpoint, Region, Bucket, AccessKey, Secret string
		PathStyle                                         bool
	}
	if !decode(w, r, &in) {
		return
	}
	err := h.store.CreateBucket(r.Context(), domain.Bucket{Name: in.Name, Endpoint: in.Endpoint, Region: in.Region, Bucket: in.Bucket,
		PathStyle: in.PathStyle, AccessKey: in.AccessKey, Secret: h.encrypt(in.Secret)})
	finish(w, http.StatusCreated, err, "bucket registered", "by", by.Username, "bucket", in.Name)
}

// test shows the admin the detail of the error: they need it to fix it.
func (h *buckets) test(w http.ResponseWriter, r *http.Request, _ domain.User) {
	reply := map[string]any{"ok": true, "message": "Listing, writing and deleting work."}
	if err := h.storage.Test(r.Context(), pathID(r, "id")); err != nil {
		reply = failedTest(err)
	}
	httpx.JSON(w, http.StatusOK, reply)
}

// failedTest names the failed step apart from the detail, so the panel can translate the sentence.
func failedTest(err error) map[string]any {
	reply := map[string]any{"ok": false, "message": "Failed to " + err.Error()}
	var check objects.CheckError
	if errors.As(err, &check) {
		reply["step"], reply["detail"] = check.Step, check.Err.Error()
	}
	return reply
}

func (h *buckets) credentials(w http.ResponseWriter, r *http.Request, by domain.User) {
	var in struct{ AccessKey, Secret string }
	if !decode(w, r, &in) {
		return
	}
	id := pathID(r, "id")
	err := h.store.SetBucketCredentials(r.Context(), id, in.AccessKey, h.encrypt(in.Secret))
	finish(w, http.StatusNoContent, err, "credentials changed", "by", by.Username, "bucket_id", id)
}

func (h *buckets) delete(w http.ResponseWriter, r *http.Request, by domain.User) {
	id := pathID(r, "id")
	err := h.store.DeleteBucket(r.Context(), id)
	if err == nil {
		h.storage.Forget(id)
	}
	finish(w, http.StatusNoContent, err, "bucket removed", "by", by.Username, "bucket_id", id)
}
