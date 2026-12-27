// S3 simulado en memoria para probar Blobgate en local (path-style, cualquier credencial).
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
