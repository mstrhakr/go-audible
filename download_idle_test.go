package audible

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDownloadIdleTimeout(t *testing.T) {
	for _, mode := range []string{"license", "headers", "body", "progress", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			var server *httptest.Server
			stop := make(chan struct{})
			server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/licenserequest") {
					if mode == "license" || mode == "cancel" {
						select {
						case <-r.Context().Done():
						case <-stop:
						}
						return
					}
					_, _ = fmt.Fprintf(w, `{"content_license":{"status_code":"Ok","content_url":%q}}`, server.URL+"/download")
					return
				}
				if mode == "headers" {
					select {
					case <-r.Context().Done():
					case <-stop:
					}
					return
				}
				w.WriteHeader(http.StatusOK)
				flusher := w.(http.Flusher)
				if mode == "body" {
					_, _ = w.Write([]byte("partial"))
					flusher.Flush()
					select {
					case <-r.Context().Done():
					case <-stop:
					}
					return
				}
				for i := 0; i < 6; i++ {
					if _, err := w.Write([]byte(strings.Repeat("x", 1024))); err != nil {
						return
					}
					flusher.Flush()
					time.Sleep(60 * time.Millisecond)
				}
			}))
			defer server.Close()
			defer close(stop)

			client := NewClient(MarketplaceUS)
			client.SetAPIEndpoint(server.URL)
			client.SetCredentials(&Credentials{
				ADPToken: "token", AccessToken: "access",
				DevicePrivateKey: generateTestPrivateKey(t), ExpiresAt: time.Now().Add(time.Hour),
			})
			ctx := context.Background()
			if mode == "cancel" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 50*time.Millisecond)
				defer cancel()
			}
			writer := &testDownloadWriter{}
			written, err := client.DownloadBookWithOptions(ctx, "B001", writer, WithDownloadIdleTimeout(200*time.Millisecond))
			switch mode {
			case "progress":
				if err != nil || written != 6*1024 || !writer.completed {
					t.Fatalf("active download: written=%d, completed=%v, error=%v", written, writer.completed, err)
				}
			case "cancel":
				if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, ErrDownloadStalled) {
					t.Fatalf("parent cancellation error = %v", err)
				}
			default:
				if !errors.Is(err, ErrDownloadStalled) {
					t.Fatalf("stall error = %v", err)
				}
			}
		})
	}
}
