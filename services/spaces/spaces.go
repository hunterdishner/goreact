package spaces

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"

	"github.com/hunterdishner/sillplate/config"
)

var allowedImageContentTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// ErrInvalidContentType means the MIME type is not allowed for uploads.
var ErrInvalidContentType = errors.New("unsupported image content type")

// Client talks to S3-compatible storage (e.g. DigitalOcean Spaces).
type Client struct {
	bucket    string
	keyPrefix string
	maxBytes  int64
	putExpiry time.Duration
	getExpiry time.Duration
	api       *s3.Client
	presign   *s3.PresignClient
}

// Configured reports whether all Spaces env vars are set.
func Configured(cfg *config.Config) bool {
	return strings.TrimSpace(cfg.SpacesEndpoint) != "" &&
		strings.TrimSpace(cfg.SpacesRegion) != "" &&
		strings.TrimSpace(cfg.SpacesBucket) != "" &&
		strings.TrimSpace(cfg.SpacesAccessKey) != "" &&
		strings.TrimSpace(cfg.SpacesSecretKey) != ""
}

// New returns nil, nil when Spaces is not configured.
func New(cfg *config.Config) (*Client, error) {
	if !Configured(cfg) {
		return nil, nil
	}

	maxBytes := cfg.SpacesMaxImageBytes
	if maxBytes <= 0 {
		maxBytes = 10 << 20
	}
	putMin := cfg.SpacesPresignPutMinutes
	if putMin <= 0 {
		putMin = 15
	}
	getMin := cfg.SpacesPresignGetMinutes
	if getMin <= 0 {
		getMin = 60
	}

	prefix := strings.Trim(strings.TrimSpace(cfg.SpacesObjectPrefix), "/")
	if prefix == "" {
		prefix = "dev"
	}

	awsCfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(strings.TrimSpace(cfg.SpacesRegion)),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(
			strings.TrimSpace(cfg.SpacesAccessKey),
			strings.TrimSpace(cfg.SpacesSecretKey),
			"",
		)),
	)
	if err != nil {
		return nil, fmt.Errorf("spaces aws config: %w", err)
	}

	endpoint := strings.TrimSpace(cfg.SpacesEndpoint)
	api := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	})

	return &Client{
		bucket:    strings.TrimSpace(cfg.SpacesBucket),
		keyPrefix: prefix,
		maxBytes:  maxBytes,
		putExpiry: time.Duration(putMin) * time.Minute,
		getExpiry: time.Duration(getMin) * time.Minute,
		api:       api,
		presign:   s3.NewPresignClient(api),
	}, nil
}

// MaxBytes returns the configured upload size limit.
func (c *Client) MaxBytes() int64 {
	return c.maxBytes
}

// ExtensionForContentType returns a file extension including dot, or ErrInvalidContentType.
func ExtensionForContentType(ct string) (string, error) {
	ct = strings.TrimSpace(strings.ToLower(ct))
	ext, ok := allowedImageContentTypes[ct]
	if !ok {
		return "", ErrInvalidContentType
	}
	return ext, nil
}

// NewUserObjectKey builds `{prefix}/users/{userID}/{uuid}{ext}` for template uploads.
func (c *Client) NewUserObjectKey(userID int64, contentType string) (objectKey string, err error) {
	ext, err := ExtensionForContentType(contentType)
	if err != nil {
		return "", err
	}
	id, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	objectKey = fmt.Sprintf("%s/users/%d/%s%s", c.keyPrefix, userID, id.String(), ext)
	return objectKey, nil
}

// ExpectedUserPrefix is the key prefix for objects owned by userID (trailing slash).
func (c *Client) ExpectedUserPrefix(userID int64) string {
	return fmt.Sprintf("%s/users/%d/", c.keyPrefix, userID)
}

// KeyBelongsToUser reports whether key is exactly one segment under the user prefix (uuid.ext).
func (c *Client) KeyBelongsToUser(objectKey string, userID int64) bool {
	prefix := c.ExpectedUserPrefix(userID)
	if !strings.HasPrefix(objectKey, prefix) {
		return false
	}
	suffix := strings.TrimPrefix(objectKey, prefix)
	if suffix == "" || strings.Contains(suffix, "/") {
		return false
	}
	base := path.Base(suffix)
	nameExt := strings.SplitN(base, ".", 2)
	if len(nameExt) != 2 {
		return false
	}
	_, err := uuid.Parse(nameExt[0])
	return err == nil
}

// PresignPut returns a URL and headers the browser must send with PUT.
func (c *Client) PresignPut(ctx context.Context, objectKey, contentType string) (url string, headers map[string]string, err error) {
	out, err := c.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(c.bucket),
		Key:         aws.String(objectKey),
		ContentType: aws.String(contentType),
	}, s3.WithPresignExpires(c.putExpiry))
	if err != nil {
		return "", nil, err
	}
	h := map[string]string{}
	for k, v := range out.SignedHeader {
		if len(v) > 0 {
			h[k] = v[0]
		}
	}
	return out.URL, h, nil
}

// PresignGet returns a short-lived read URL.
func (c *Client) PresignGet(ctx context.Context, objectKey string) (string, error) {
	out, err := c.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(objectKey),
	}, s3.WithPresignExpires(c.getExpiry))
	if err != nil {
		return "", err
	}
	return out.URL, nil
}

// HeadObject fetches size and content type from storage.
func (c *Client) HeadObject(ctx context.Context, objectKey string) (size int64, contentType string, err error) {
	out, err := c.api.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return 0, "", err
	}
	if out.ContentLength != nil {
		size = *out.ContentLength
	}
	if out.ContentType != nil {
		contentType = strings.TrimSpace(*out.ContentType)
	}
	return size, contentType, nil
}

// DeleteObject removes one object.
func (c *Client) DeleteObject(ctx context.Context, objectKey string) error {
	_, err := c.api.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(objectKey),
	})
	return err
}
