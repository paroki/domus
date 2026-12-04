package s3x_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/paroki/domus/internal/platform/s3x"
	"github.com/stretchr/testify/require"
)

func TestNewValidation(t *testing.T) {
	t.Run("missing endpoint", func(t *testing.T) {
		_, err := s3x.New(s3x.Config{Bucket: "b", AccessKeyID: "ak", SecretAccessKey: "sk"})
		require.Error(t, err)
	})
	t.Run("invalid public base url", func(t *testing.T) {
		_, err := s3x.New(s3x.Config{
			Endpoint:        "https://s3.example.com",
			Bucket:          "b",
			AccessKeyID:     "ak",
			SecretAccessKey: "sk",
			PublicBaseURL:   "ftp://cdn.example.com",
		})
		require.Error(t, err)
	})
	t.Run("base client without bucket requires ForBucket for object ops", func(t *testing.T) {
		c, err := s3x.New(s3x.Config{
			Endpoint:        "https://s3.example.com",
			AccessKeyID:     "AKIA123",
			SecretAccessKey: "secret",
			ForcePathStyle:  true,
		})
		require.NoError(t, err)
		require.NotNil(t, c)
		require.Error(t, c.EnsureBucket(context.Background()))
		require.Error(t, c.PutObject(context.Background(), "a.pdf", []byte("x"), "application/pdf"))
		_, _, err = c.GetObject(context.Background(), "a.pdf")
		require.Error(t, err)
		require.Error(t, c.DeleteObject(context.Background(), "a.pdf"))
		_, err = c.PresignGetObject("a.pdf", time.Hour, nil)
		require.Error(t, err)
		_, _, err = c.ResolveURLs("a.pdf", time.Hour)
		require.Error(t, err)

		_, err = c.ForBucket("")
		require.Error(t, err)
		_, err = c.ForBucket("bad/bucket")
		require.Error(t, err)

		scoped, err := c.ForBucket("cantus")
		require.NoError(t, err)
		u, err := scoped.PresignGetObject("2026/05/song.mp3", time.Hour, nil)
		require.NoError(t, err)
		require.Contains(t, u, "/cantus/2026/05/song.mp3")
	})
	t.Run("valid minimal config", func(t *testing.T) {
		c, err := s3x.New(s3x.Config{
			Endpoint:        "https://s3.example.com",
			Bucket:          "domus-media",
			AccessKeyID:     "AKIA123",
			SecretAccessKey: "secret",
			ForcePathStyle:  true,
		})
		require.NoError(t, err)
		require.NotNil(t, c)
	})
}

func TestPutObject_PathStyleAndSigV4(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotAmzDate, gotContentHash, gotContentType string
	var gotBody []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotAmzDate = r.Header.Get("x-amz-date")
		gotContentHash = r.Header.Get("x-amz-content-sha256")
		gotContentType = r.Header.Get("Content-Type")
		var err error
		gotBody, err = io.ReadAll(r.Body)
		require.NoError(t, err)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	fixedTime := time.Date(2026, 5, 1, 10, 30, 0, 0, time.UTC)
	c, err := s3x.New(s3x.Config{
		Endpoint:        srv.URL,
		Region:          "ap-southeast-1",
		Bucket:          "domus-media",
		AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		ForcePathStyle:  true,
		Now:             func() time.Time { return fixedTime },
	})
	require.NoError(t, err)

	payload := []byte("hello cantus")
	err = c.PutObject(context.Background(), "cantus/2026/05/test.pdf", payload, "application/pdf")
	require.NoError(t, err)

	require.Equal(t, http.MethodPut, gotMethod)
	require.Equal(t, "/domus-media/cantus/2026/05/test.pdf", gotPath)
	require.Equal(t, payload, gotBody)
	require.Equal(t, "application/pdf", gotContentType)
	require.Equal(t, "20260501T103000Z", gotAmzDate)
	require.NotEmpty(t, gotContentHash)
	require.True(t, strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20260501/ap-southeast-1/s3/aws4_request,"))
	require.Contains(t, gotAuth, "SignedHeaders=content-type;host;x-amz-content-sha256;x-amz-date")
	require.Contains(t, gotAuth, "Signature=")
}

func TestPutObject_ErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "AccessDenied", http.StatusForbidden)
	}))
	defer srv.Close()

	c, err := s3x.New(s3x.Config{
		Endpoint:        srv.URL,
		Bucket:          "domus-media",
		AccessKeyID:     "ak",
		SecretAccessKey: "sk",
		ForcePathStyle:  true,
	})
	require.NoError(t, err)

	err = c.PutObject(context.Background(), "cantus/2026/05/test.pdf", []byte("x"), "application/pdf")
	require.Error(t, err)
	require.Contains(t, err.Error(), "403")
}

func TestGetObject_PathStyleAndSigV4(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotAmzDate, gotContentHash string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotAmzDate = r.Header.Get("x-amz-date")
		gotContentHash = r.Header.Get("x-amz-content-sha256")
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4\n"))
	}))
	defer srv.Close()

	fixedTime := time.Date(2026, 5, 1, 10, 30, 0, 0, time.UTC)
	c, err := s3x.New(s3x.Config{
		Endpoint:        srv.URL,
		Region:          "ap-southeast-1",
		Bucket:          "domus-media",
		AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
		ForcePathStyle:  true,
		Now:             func() time.Time { return fixedTime },
	})
	require.NoError(t, err)

	data, ct, err := c.GetObject(context.Background(), "agent/1/2/2026/05/doc.pdf")
	require.NoError(t, err)
	require.Equal(t, []byte("%PDF-1.4\n"), data)
	require.Equal(t, "application/pdf", ct)
	require.Equal(t, http.MethodGet, gotMethod)
	require.Equal(t, "/domus-media/agent/1/2/2026/05/doc.pdf", gotPath)
	require.Equal(t, "20260501T103000Z", gotAmzDate)
	require.Equal(t, "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855", gotContentHash)
	require.True(t, strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20260501/ap-southeast-1/s3/aws4_request,"))
	require.Contains(t, gotAuth, "SignedHeaders=host;x-amz-content-sha256;x-amz-date")
}

func TestGetObject_ErrorStatusAndInvalidKey(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "NoSuchKey", http.StatusNotFound)
	}))
	defer srv.Close()

	c, err := s3x.New(s3x.Config{
		Endpoint:        srv.URL,
		Bucket:          "domus-media",
		AccessKeyID:     "ak",
		SecretAccessKey: "sk",
		ForcePathStyle:  true,
	})
	require.NoError(t, err)

	_, _, err = c.GetObject(context.Background(), "agent/1/2/missing.pdf")
	require.Error(t, err)
	require.Contains(t, err.Error(), "404")

	_, _, err = c.GetObject(context.Background(), "../escape")
	require.Error(t, err)
}

func TestPresignAndResolveURLs(t *testing.T) {
	fixedTime := time.Date(2026, 5, 1, 10, 30, 0, 0, time.UTC)

	t.Run("presigned path-style", func(t *testing.T) {
		c, err := s3x.New(s3x.Config{
			Endpoint:        "https://s3.example.com",
			Region:          "us-east-1",
			Bucket:          "domus-media",
			AccessKeyID:     "AKIA123",
			SecretAccessKey: "secret123",
			ForcePathStyle:  true,
			Now:             func() time.Time { return fixedTime },
		})
		require.NoError(t, err)

		viewURL, downloadURL, err := c.ResolveURLs("cantus/2026/05/song.mp3", time.Hour)
		require.NoError(t, err)

		vu, err := url.Parse(viewURL)
		require.NoError(t, err)
		require.Equal(t, "https", vu.Scheme)
		require.Equal(t, "s3.example.com", vu.Host)
		require.Equal(t, "/domus-media/cantus/2026/05/song.mp3", vu.Path)
		require.Equal(t, "AWS4-HMAC-SHA256", vu.Query().Get("X-Amz-Algorithm"))
		require.Equal(t, "3600", vu.Query().Get("X-Amz-Expires"))
		require.Equal(t, "host", vu.Query().Get("X-Amz-SignedHeaders"))
		require.NotEmpty(t, vu.Query().Get("X-Amz-Signature"))
		require.Empty(t, vu.Query().Get("response-content-disposition"))

		du, err := url.Parse(downloadURL)
		require.NoError(t, err)
		require.Equal(t, "attachment", du.Query().Get("response-content-disposition"))
		require.NotEmpty(t, du.Query().Get("X-Amz-Signature"))
		require.NotEqual(t, vu.Query().Get("X-Amz-Signature"), du.Query().Get("X-Amz-Signature"))
	})

	t.Run("virtual-hosted style", func(t *testing.T) {
		c, err := s3x.New(s3x.Config{
			Endpoint:        "https://s3.example.com",
			Bucket:          "domus-media",
			AccessKeyID:     "AKIA123",
			SecretAccessKey: "secret123",
			ForcePathStyle:  false,
			Now:             func() time.Time { return fixedTime },
		})
		require.NoError(t, err)

		uStr, err := c.PresignGetObject("cantus/2026/05/song.mp3", time.Hour, nil)
		require.NoError(t, err)
		u, err := url.Parse(uStr)
		require.NoError(t, err)
		require.Equal(t, "domus-media.s3.example.com", u.Host)
		require.Equal(t, "/cantus/2026/05/song.mp3", u.Path)
	})

	t.Run("public base url override", func(t *testing.T) {
		c, err := s3x.New(s3x.Config{
			Endpoint:        "https://s3.example.com",
			Bucket:          "domus-media",
			AccessKeyID:     "AKIA123",
			SecretAccessKey: "secret123",
			PublicBaseURL:   "https://cdn.example.com/",
			ForcePathStyle:  true,
		})
		require.NoError(t, err)

		viewURL, downloadURL, err := c.ResolveURLs("cantus/2026/05/partitur.pdf", time.Hour)
		require.NoError(t, err)
		require.Equal(t, "https://cdn.example.com/cantus/2026/05/partitur.pdf", viewURL)
		require.Equal(t, "https://cdn.example.com/cantus/2026/05/partitur.pdf", downloadURL)
	})
}

func TestEnsureBucket(t *testing.T) {
	t.Run("existing bucket returns nil on HEAD 200", func(t *testing.T) {
		var methods []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			methods = append(methods, r.Method+" "+r.URL.Path)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		base, err := s3x.New(s3x.Config{
			Endpoint:        srv.URL,
			AccessKeyID:     "ak",
			SecretAccessKey: "sk",
			ForcePathStyle:  true,
		})
		require.NoError(t, err)
		c, err := base.ForBucket("cantus")
		require.NoError(t, err)

		require.NoError(t, c.EnsureBucket(context.Background()))
		require.Equal(t, []string{"HEAD /cantus"}, methods)
	})

	t.Run("creates bucket on HEAD 404 with empty body for us-east-1 and auto", func(t *testing.T) {
		for _, region := range []string{"us-east-1", "auto"} {
			t.Run(region, func(t *testing.T) {
				var putBody []byte
				var methods []string
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					methods = append(methods, r.Method+" "+r.URL.Path)
					if r.Method == http.MethodHead {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					var err error
					putBody, err = io.ReadAll(r.Body)
					require.NoError(t, err)
					w.WriteHeader(http.StatusOK)
				}))
				defer srv.Close()

				c, err := s3x.New(s3x.Config{
					Endpoint:        srv.URL,
					Region:          region,
					Bucket:          "event",
					AccessKeyID:     "ak",
					SecretAccessKey: "sk",
					ForcePathStyle:  true,
				})
				require.NoError(t, err)
				require.NoError(t, c.EnsureBucket(context.Background()))
				require.Equal(t, []string{"HEAD /event", "PUT /event"}, methods)
				require.Empty(t, putBody)
			})
		}
	})

	t.Run("creates bucket with LocationConstraint for non-default region", func(t *testing.T) {
		var putBody, contentType string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			contentType = r.Header.Get("Content-Type")
			b, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			putBody = string(b)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		c, err := s3x.New(s3x.Config{
			Endpoint:        srv.URL,
			Region:          "ap-southeast-1",
			Bucket:          "umat",
			AccessKeyID:     "ak",
			SecretAccessKey: "sk",
			ForcePathStyle:  true,
		})
		require.NoError(t, err)
		require.NoError(t, c.EnsureBucket(context.Background()))
		require.Equal(t, "application/xml", contentType)
		require.Contains(t, putBody, "<LocationConstraint>ap-southeast-1</LocationConstraint>")
	})

	t.Run("treats 409 BucketAlreadyOwnedByYou as idempotent success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`<Error><Code>BucketAlreadyOwnedByYou</Code></Error>`))
		}))
		defer srv.Close()

		c, err := s3x.New(s3x.Config{
			Endpoint:        srv.URL,
			Bucket:          "whatsapp",
			AccessKeyID:     "ak",
			SecretAccessKey: "sk",
			ForcePathStyle:  true,
		})
		require.NoError(t, err)
		require.NoError(t, c.EnsureBucket(context.Background()))
	})

	t.Run("fails on non-404 HEAD or PUT error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "AccessDenied", http.StatusForbidden)
		}))
		defer srv.Close()

		c, err := s3x.New(s3x.Config{
			Endpoint:        srv.URL,
			Bucket:          "cantus",
			AccessKeyID:     "ak",
			SecretAccessKey: "sk",
			ForcePathStyle:  true,
		})
		require.NoError(t, err)
		err = c.EnsureBucket(context.Background())
		require.Error(t, err)
		require.Contains(t, err.Error(), "403")
	})
}
