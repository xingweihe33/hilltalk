package oss

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var ErrNotConfigured = errors.New("object storage is not configured")

type Store interface {
	Presign(context.Context, string, string, int64) (UploadTicket, error)
	Put(context.Context, string, string, string, int64, io.Reader, int64) (UploadResult, error)
}

type Client struct {
	internal               *s3.Client
	presigner              *s3.PresignClient
	bucket, publicEndpoint string
}
type Config struct {
	Endpoint, PublicEndpoint, Region, Bucket, AccessKey, SecretKey string
	UsePathStyle                                                   bool
	ManageBucket                                                   bool
}
type UploadTicket struct {
	Method    string            `json:"method"`
	UploadURL string            `json:"uploadUrl"`
	PublicURL string            `json:"publicUrl"`
	ObjectKey string            `json:"objectKey"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt time.Time         `json:"expiresAt"`
}
type UploadResult struct {
	PublicURL   string `json:"publicUrl"`
	ObjectKey   string `json:"objectKey"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

func New(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.Endpoint == "" || cfg.PublicEndpoint == "" || cfg.Bucket == "" || cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, ErrNotConfigured
	}
	provider := credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, "")
	base, err := awscfg.LoadDefaultConfig(ctx, awscfg.WithRegion(cfg.Region), awscfg.WithCredentialsProvider(provider))
	if err != nil {
		return nil, err
	}
	internal := s3.NewFromConfig(base, func(o *s3.Options) { o.BaseEndpoint = aws.String(cfg.Endpoint); o.UsePathStyle = cfg.UsePathStyle })
	publicClient := s3.NewFromConfig(base, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(cfg.PublicEndpoint)
		o.UsePathStyle = cfg.UsePathStyle
	})
	client := &Client{internal: internal, presigner: s3.NewPresignClient(publicClient), bucket: cfg.Bucket, publicEndpoint: strings.TrimRight(cfg.PublicEndpoint, "/")}
	if cfg.ManageBucket {
		if err := client.ensureBucket(ctx); err != nil {
			return nil, err
		}
	}
	return client, nil
}

func (c *Client) ensureBucket(ctx context.Context) error {
	if _, err := c.internal.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(c.bucket)}); err != nil {
		if _, createErr := c.internal.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(c.bucket)}); createErr != nil {
			return fmt.Errorf("create S3 bucket: %w", createErr)
		}
	}
	policy := map[string]any{"Version": "2012-10-17", "Statement": []map[string]any{{"Effect": "Allow", "Principal": map[string]any{"AWS": []string{"*"}}, "Action": []string{"s3:GetObject"}, "Resource": []string{fmt.Sprintf("arn:aws:s3:::%s/*", c.bucket)}}}}
	body, _ := json.Marshal(policy)
	_, err := c.internal.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{Bucket: aws.String(c.bucket), Policy: aws.String(string(body))})
	if err != nil {
		return fmt.Errorf("set S3 bucket policy: %w", err)
	}
	return nil
}

func (c *Client) Presign(ctx context.Context, kind, filename string, userID int64) (UploadTicket, error) {
	safe := path.Base(strings.ReplaceAll(filename, "\\", "/"))
	if safe == "." || safe == "/" || safe == "" {
		return UploadTicket{}, errors.New("invalid filename")
	}
	extension := strings.ToLower(path.Ext(safe))
	contentTypes := map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp", ".gif": "image/gif"}
	contentType, ok := contentTypes[extension]
	if !ok {
		return UploadTicket{}, errors.New("only jpg, jpeg, png, webp, and gif images are allowed")
	}
	key := fmt.Sprintf("%s/%d/%d-%s", kind, userID, time.Now().UnixNano(), safe)
	expiresAt := time.Now().Add(15 * time.Minute)
	out, err := c.presigner.PresignPutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(c.bucket), Key: aws.String(key), ContentType: aws.String(contentType)}, func(options *s3.PresignOptions) { options.Expires = 15 * time.Minute })
	if err != nil {
		return UploadTicket{}, err
	}
	return UploadTicket{Method: http.MethodPut, UploadURL: out.URL, PublicURL: c.publicEndpoint + "/" + url.PathEscape(c.bucket) + "/" + escapeKey(key), ObjectKey: key, Headers: map[string]string{"Content-Type": contentType}, ExpiresAt: expiresAt}, nil
}

func (c *Client) Put(ctx context.Context, kind, extension, contentType string, userID int64, body io.Reader, size int64) (UploadResult, error) {
	key := fmt.Sprintf("%s/%d/%d%s", kind, userID, time.Now().UnixNano(), extension)
	_, err := c.internal.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(c.bucket), Key: aws.String(key), Body: body, ContentType: aws.String(contentType), ContentLength: aws.Int64(size)})
	if err != nil {
		return UploadResult{}, err
	}
	return UploadResult{PublicURL: c.publicEndpoint + "/" + url.PathEscape(c.bucket) + "/" + escapeKey(key), ObjectKey: key, ContentType: contentType, Size: size}, nil
}

func escapeKey(key string) string {
	parts := strings.Split(key, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}
