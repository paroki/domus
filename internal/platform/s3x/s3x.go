package s3x

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	defaultRegion      = "us-east-1"
	defaultPresignTTL  = time.Hour
	maxPresignTTL      = 7 * 24 * time.Hour
	sigV4Algorithm     = "AWS4-HMAC-SHA256"
	unsignedPayload    = "UNSIGNED-PAYLOAD"
	maxErrResponseRead = 4096
)

// Config configures an S3-compatible object storage client.
type Config struct {
	Endpoint        string
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	PublicBaseURL   string
	ForcePathStyle  bool
	HTTPClient      *http.Client
	Now             func() time.Time
}

// Client performs AWS Signature Version 4 authenticated requests against an S3-compatible endpoint.
type Client struct {
	cfg           Config
	endpointURL   *url.URL
	publicBaseURL string
	httpClient    *http.Client
	now           func() time.Time
}

// New validates cfg and constructs a Client.
func New(cfg Config) (*Client, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("s3x: endpoint must be a valid http:// or https:// URL")
	}

	bucket := strings.TrimSpace(cfg.Bucket)
	if bucket != "" {
		var bErr error
		bucket, bErr = normalizeBucket(bucket)
		if bErr != nil {
			return nil, bErr
		}
	}
	accessKey := strings.TrimSpace(cfg.AccessKeyID)
	if accessKey == "" {
		return nil, errors.New("s3x: access key ID is required")
	}
	secretKey := strings.TrimSpace(cfg.SecretAccessKey)
	if secretKey == "" {
		return nil, errors.New("s3x: secret access key is required")
	}

	region := strings.TrimSpace(cfg.Region)
	if region == "" {
		region = defaultRegion
	}

	var publicBase string
	if rawPub := strings.TrimSpace(cfg.PublicBaseURL); rawPub != "" {
		pubURL, pubErr := url.Parse(rawPub)
		if pubErr != nil || (pubURL.Scheme != "http" && pubURL.Scheme != "https") || pubURL.Host == "" {
			return nil, errors.New("s3x: public base URL must be a valid http:// or https:// URL")
		}
		publicBase = strings.TrimRight(rawPub, "/")
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	cfg.Endpoint = strings.TrimRight(endpoint, "/")
	cfg.Region = region
	cfg.Bucket = bucket
	cfg.AccessKeyID = accessKey
	cfg.SecretAccessKey = secretKey
	cfg.PublicBaseURL = publicBase

	return &Client{
		cfg:           cfg,
		endpointURL:   u,
		publicBaseURL: publicBase,
		httpClient:    httpClient,
		now:           nowFn,
	}, nil
}

// ForBucket returns a shallow copy of Client scoped to bucket.
func (c *Client) ForBucket(bucket string) (*Client, error) {
	b, err := normalizeBucket(bucket)
	if err != nil {
		return nil, err
	}
	cp := *c
	cp.cfg.Bucket = b
	return &cp, nil
}

// EnsureBucket verifies that the configured bucket exists via HEAD and creates
// it via S3 CreateBucket (PUT) when absent. BucketAlreadyOwnedByYou /
// BucketAlreadyExists responses are treated as idempotent success.
func (c *Client) EnsureBucket(ctx context.Context) error {
	if c.cfg.Bucket == "" {
		return errors.New("s3x: bucket is required")
	}

	host, canonicalURI := c.bucketLocation()
	targetURL := fmt.Sprintf("%s://%s%s", c.endpointURL.Scheme, host, canonicalURI)

	headReq, err := http.NewRequestWithContext(ctx, http.MethodHead, targetURL, nil)
	if err != nil {
		return fmt.Errorf("s3x: build head bucket request: %w", err)
	}
	headReq.Host = host

	now := c.now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	emptyHash := sha256Hex(nil)
	headHeaders := map[string]string{
		"host":                 host,
		"x-amz-content-sha256": emptyHash,
		"x-amz-date":           amzDate,
	}
	headReq.Header.Set("x-amz-content-sha256", emptyHash)
	headReq.Header.Set("x-amz-date", amzDate)
	c.signRequest(headReq, http.MethodHead, canonicalURI, emptyHash, amzDate, dateStamp, headHeaders)

	headResp, err := c.httpClient.Do(headReq)
	if err != nil {
		return fmt.Errorf("s3x: head bucket %q: %w", c.cfg.Bucket, err)
	}
	headBody, _ := io.ReadAll(io.LimitReader(headResp.Body, maxErrResponseRead))
	_ = headResp.Body.Close()

	if headResp.StatusCode >= http.StatusOK && headResp.StatusCode < http.StatusMultipleChoices {
		return nil
	}
	if headResp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("s3x: head bucket %q failed with status %d: %s", c.cfg.Bucket, headResp.StatusCode, strings.TrimSpace(string(headBody)))
	}

	var payload []byte
	if c.cfg.Region != defaultRegion && !strings.EqualFold(c.cfg.Region, "auto") {
		payload = fmt.Appendf(nil, `<CreateBucketConfiguration xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><LocationConstraint>%s</LocationConstraint></CreateBucketConfiguration>`, c.cfg.Region)
	}

	var bodyReader io.Reader
	if len(payload) > 0 {
		bodyReader = bytes.NewReader(payload)
	}
	putReq, err := http.NewRequestWithContext(ctx, http.MethodPut, targetURL, bodyReader)
	if err != nil {
		return fmt.Errorf("s3x: build create bucket request: %w", err)
	}
	putReq.Host = host
	putReq.ContentLength = int64(len(payload))

	now = c.now().UTC()
	amzDate = now.Format("20060102T150405Z")
	dateStamp = now.Format("20060102")
	payloadHash := sha256Hex(payload)
	putHeaders := map[string]string{
		"host":                 host,
		"x-amz-content-sha256": payloadHash,
		"x-amz-date":           amzDate,
	}
	putReq.Header.Set("x-amz-content-sha256", payloadHash)
	putReq.Header.Set("x-amz-date", amzDate)
	if len(payload) > 0 {
		putHeaders["content-type"] = "application/xml"
		putReq.Header.Set("Content-Type", "application/xml")
	}
	c.signRequest(putReq, http.MethodPut, canonicalURI, payloadHash, amzDate, dateStamp, putHeaders)

	putResp, err := c.httpClient.Do(putReq)
	if err != nil {
		return fmt.Errorf("s3x: create bucket %q: %w", c.cfg.Bucket, err)
	}
	putBody, _ := io.ReadAll(io.LimitReader(putResp.Body, maxErrResponseRead))
	_ = putResp.Body.Close()

	if putResp.StatusCode >= http.StatusOK && putResp.StatusCode < http.StatusMultipleChoices {
		return nil
	}
	if putResp.StatusCode == http.StatusConflict {
		msg := string(putBody)
		if strings.Contains(msg, "BucketAlreadyOwnedByYou") || strings.Contains(msg, "BucketAlreadyExists") {
			return nil
		}
	}
	return fmt.Errorf("s3x: create bucket %q failed with status %d: %s", c.cfg.Bucket, putResp.StatusCode, strings.TrimSpace(string(putBody)))
}

// PutObject uploads data to key with contentType using AWS4-HMAC-SHA256 header signing.
func (c *Client) PutObject(ctx context.Context, key string, data []byte, contentType string) error {
	if c.cfg.Bucket == "" {
		return errors.New("s3x: bucket is required")
	}
	cleanKey, err := normalizeKey(key)
	if err != nil {
		return err
	}

	host, canonicalURI := c.objectLocation(cleanKey)
	targetURL := fmt.Sprintf("%s://%s%s", c.endpointURL.Scheme, host, canonicalURI)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, targetURL, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("s3x: build request: %w", err)
	}
	req.Host = host
	req.ContentLength = int64(len(data))

	now := c.now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	payloadHash := sha256Hex(data)

	headers := map[string]string{
		"host":                 host,
		"x-amz-content-sha256": payloadHash,
		"x-amz-date":           amzDate,
	}
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDate)
	if ct := strings.TrimSpace(contentType); ct != "" {
		headers["content-type"] = ct
		req.Header.Set("Content-Type", ct)
	}

	c.signRequest(req, http.MethodPut, canonicalURI, payloadHash, amzDate, dateStamp, headers)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("s3x: put object %q: %w", cleanKey, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrResponseRead))
		return fmt.Errorf("s3x: put object %q failed with status %d: %s", cleanKey, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// GetObject downloads the object at key using AWS4-HMAC-SHA256 header signing,
// returning its bytes and Content-Type response header.
func (c *Client) GetObject(ctx context.Context, key string) ([]byte, string, error) {
	if c.cfg.Bucket == "" {
		return nil, "", errors.New("s3x: bucket is required")
	}
	cleanKey, err := normalizeKey(key)
	if err != nil {
		return nil, "", err
	}

	host, canonicalURI := c.objectLocation(cleanKey)
	targetURL := fmt.Sprintf("%s://%s%s", c.endpointURL.Scheme, host, canonicalURI)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("s3x: build request: %w", err)
	}
	req.Host = host

	now := c.now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	payloadHash := sha256Hex(nil)

	headers := map[string]string{
		"host":                 host,
		"x-amz-content-sha256": payloadHash,
		"x-amz-date":           amzDate,
	}
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDate)

	c.signRequest(req, http.MethodGet, canonicalURI, payloadHash, amzDate, dateStamp, headers)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("s3x: get object %q: %w", cleanKey, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrResponseRead))
		return nil, "", fmt.Errorf("s3x: get object %q failed with status %d: %s", cleanKey, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("s3x: read object %q: %w", cleanKey, err)
	}
	return data, resp.Header.Get("Content-Type"), nil
}

// DeleteObject removes the object at key using AWS4-HMAC-SHA256 header signing.
// A 404 Not Found response is treated as success for idempotency.
func (c *Client) DeleteObject(ctx context.Context, key string) error {
	if c.cfg.Bucket == "" {
		return errors.New("s3x: bucket is required")
	}
	cleanKey, err := normalizeKey(key)
	if err != nil {
		return err
	}

	host, canonicalURI := c.objectLocation(cleanKey)
	targetURL := fmt.Sprintf("%s://%s%s", c.endpointURL.Scheme, host, canonicalURI)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, targetURL, nil)
	if err != nil {
		return fmt.Errorf("s3x: build request: %w", err)
	}
	req.Host = host

	now := c.now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	payloadHash := sha256Hex(nil)

	headers := map[string]string{
		"host":                 host,
		"x-amz-content-sha256": payloadHash,
		"x-amz-date":           amzDate,
	}
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDate)

	c.signRequest(req, http.MethodDelete, canonicalURI, payloadHash, amzDate, dateStamp, headers)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("s3x: delete object %q: %w", cleanKey, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusNotFound || (resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices) {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrResponseRead))
	return fmt.Errorf("s3x: delete object %q failed with status %d: %s", cleanKey, resp.StatusCode, strings.TrimSpace(string(body)))
}

func (c *Client) signRequest(
	req *http.Request,
	method, canonicalURI, payloadHash, amzDate, dateStamp string,
	headers map[string]string,
) {
	canonicalHeaders, signedHeaders := buildCanonicalHeaders(headers)
	canonicalRequest := strings.Join([]string{
		method,
		canonicalURI,
		"",
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, c.cfg.Region)
	stringToSign := strings.Join([]string{
		sigV4Algorithm,
		amzDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signature := c.sign(dateStamp, stringToSign)
	authHeader := fmt.Sprintf(
		"%s Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		sigV4Algorithm,
		c.cfg.AccessKeyID,
		credentialScope,
		signedHeaders,
		signature,
	)
	req.Header.Set("Authorization", authHeader)
}

// PresignGetObject generates a SigV4 presigned GET URL for key valid for ttl.
func (c *Client) PresignGetObject(key string, ttl time.Duration, extraQuery url.Values) (string, error) {
	if c.cfg.Bucket == "" {
		return "", errors.New("s3x: bucket is required")
	}
	cleanKey, err := normalizeKey(key)
	if err != nil {
		return "", err
	}
	if ttl <= 0 {
		ttl = defaultPresignTTL
	}
	if ttl > maxPresignTTL {
		ttl = maxPresignTTL
	}

	host, canonicalURI := c.objectLocation(cleanKey)
	now := c.now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	credentialScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, c.cfg.Region)

	q := url.Values{}
	for k, vals := range extraQuery {
		for _, v := range vals {
			q.Add(k, v)
		}
	}
	q.Set("X-Amz-Algorithm", sigV4Algorithm)
	q.Set("X-Amz-Credential", c.cfg.AccessKeyID+"/"+credentialScope)
	q.Set("X-Amz-Date", amzDate)
	q.Set("X-Amz-Expires", strconv.Itoa(int(ttl.Seconds())))
	q.Set("X-Amz-SignedHeaders", "host")

	canonicalQuery := encodeCanonicalQuery(q)
	canonicalHeaders := "host:" + host + "\n"
	canonicalRequest := strings.Join([]string{
		http.MethodGet,
		canonicalURI,
		canonicalQuery,
		canonicalHeaders,
		"host",
		unsignedPayload,
	}, "\n")

	stringToSign := strings.Join([]string{
		sigV4Algorithm,
		amzDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	signature := c.sign(dateStamp, stringToSign)
	return fmt.Sprintf("%s://%s%s?%s&X-Amz-Signature=%s", c.endpointURL.Scheme, host, canonicalURI, canonicalQuery, signature), nil
}

// ResolveURLs returns view and download URLs for key.
// When PublicBaseURL is configured, both URLs use <publicBaseURL>/<key>.
// Otherwise, presigned GET URLs are generated with ttl.
func (c *Client) ResolveURLs(key string, ttl time.Duration) (viewURL, downloadURL string, err error) {
	if c.cfg.Bucket == "" {
		return "", "", errors.New("s3x: bucket is required")
	}
	cleanKey, err := normalizeKey(key)
	if err != nil {
		return "", "", err
	}
	if c.publicBaseURL != "" {
		u := c.publicBaseURL + "/" + encodeS3Path(cleanKey)
		return u, u, nil
	}
	viewURL, err = c.PresignGetObject(cleanKey, ttl, nil)
	if err != nil {
		return "", "", err
	}
	dlQuery := url.Values{}
	dlQuery.Set("response-content-disposition", "attachment")
	downloadURL, err = c.PresignGetObject(cleanKey, ttl, dlQuery)
	if err != nil {
		return "", "", err
	}
	return viewURL, downloadURL, nil
}

func (c *Client) bucketLocation() (host, canonicalURI string) {
	basePath := strings.TrimRight(c.endpointURL.Path, "/")
	if c.cfg.ForcePathStyle {
		return c.endpointURL.Host, basePath + "/" + encodeS3Segment(c.cfg.Bucket)
	}
	if basePath == "" {
		return c.cfg.Bucket + "." + c.endpointURL.Host, "/"
	}
	return c.cfg.Bucket + "." + c.endpointURL.Host, basePath
}

func (c *Client) objectLocation(cleanKey string) (host, canonicalURI string) {
	basePath := strings.TrimRight(c.endpointURL.Path, "/")
	encodedKey := encodeS3Path(cleanKey)
	if c.cfg.ForcePathStyle {
		return c.endpointURL.Host, basePath + "/" + encodeS3Segment(c.cfg.Bucket) + "/" + encodedKey
	}
	return c.cfg.Bucket + "." + c.endpointURL.Host, basePath + "/" + encodedKey
}

func (c *Client) sign(dateStamp, stringToSign string) string {
	kDate := hmacSHA256([]byte("AWS4"+c.cfg.SecretAccessKey), dateStamp)
	kRegion := hmacSHA256(kDate, c.cfg.Region)
	kService := hmacSHA256(kRegion, "s3")
	kSigning := hmacSHA256(kService, "aws4_request")
	return hex.EncodeToString(hmacSHA256(kSigning, stringToSign))
}

func normalizeBucket(bucket string) (string, error) {
	b := strings.TrimSpace(bucket)
	if b == "" {
		return "", errors.New("s3x: bucket is required")
	}
	if strings.ContainsAny(b, "/ \t\r\n") {
		return "", errors.New("s3x: bucket must not contain slashes or whitespace")
	}
	return b, nil
}

func normalizeKey(key string) (string, error) {
	trimmed := strings.TrimSpace(key)
	trimmed = strings.TrimLeft(trimmed, "/")
	if trimmed == "" {
		return "", errors.New("s3x: object key is required")
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == ".." || seg == "." {
			return "", errors.New("s3x: object key must not contain path traversal segments")
		}
	}
	return trimmed, nil
}

func buildCanonicalHeaders(headers map[string]string) (canonical, signed string) {
	keys := make([]string, 0, len(headers))
	for k := range headers {
		keys = append(keys, strings.ToLower(k))
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k)
		b.WriteByte(':')
		b.WriteString(strings.TrimSpace(headers[k]))
		b.WriteByte('\n')
	}
	return b.String(), strings.Join(keys, ";")
}

func encodeCanonicalQuery(q url.Values) string {
	type pair struct{ k, v string }
	pairs := make([]pair, 0, len(q))
	for k, vals := range q {
		ek := uriEncode(k)
		for _, v := range vals {
			pairs = append(pairs, pair{k: ek, v: uriEncode(v)})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].k == pairs[j].k {
			return pairs[i].v < pairs[j].v
		}
		return pairs[i].k < pairs[j].k
	})

	var b strings.Builder
	for i, p := range pairs {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(p.k)
		b.WriteByte('=')
		b.WriteString(p.v)
	}
	return b.String()
}

func encodeS3Path(key string) string {
	parts := strings.Split(key, "/")
	for i, p := range parts {
		parts[i] = encodeS3Segment(p)
	}
	return strings.Join(parts, "/")
}

func encodeS3Segment(s string) string {
	return uriEncode(s)
}

// uriEncode implements AWS SigV4 RFC 3986 percent-encoding (space as %20, ~ unescaped).
func uriEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func hmacSHA256(key []byte, data string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(data))
	return mac.Sum(nil)
}
