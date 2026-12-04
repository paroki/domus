package s3x

import (
	"net/http"
	"strings"
)

var allowedImageMIME = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// DetectImageMIME sniffs the content type of data and returns the canonical
// image MIME type and file extension when it is JPEG, PNG, or WebP.
func DetectImageMIME(data []byte) (mimeType, ext string, ok bool) {
	detected := strings.ToLower(strings.TrimSpace(http.DetectContentType(data)))
	if semi := strings.IndexByte(detected, ';'); semi >= 0 {
		detected = strings.TrimSpace(detected[:semi])
	}
	ext, ok = allowedImageMIME[detected]
	if !ok {
		return "", "", false
	}
	return detected, ext, true
}
