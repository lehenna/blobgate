// In-memory simulated S3 to try Blobgate locally (path-style, any credentials).
package main

import (
	"log"
	"net/http"

	"blobgate/internal/s3test"
)

func main() {
	log.Println("Simulated S3 on http://127.0.0.1:9100")
	log.Fatal(http.ListenAndServe("127.0.0.1:9100", s3test.New()))
}
