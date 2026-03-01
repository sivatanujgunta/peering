package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Client wraps MinIO operations for media file storage.
type Client struct {
	mc             *minio.Client
	bucket         string
	publicEndpoint string
	// Store credentials to recreate client for public endpoint presigning.
	accessKey      string
	secretKey      string
	useSSL         bool
}

// Config holds MinIO connection parameters.
type Config struct {
	Endpoint       string
	AccessKey      string
	SecretKey      string
	Bucket         string
	UseSSL         bool
	PublicEndpoint string
}

// New creates a new MinIO storage client and ensures the bucket exists.
func New(ctx context.Context, cfg Config) (*Client, error) {
	mc, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: "us-east-1",
	})
	if err != nil {
		return nil, fmt.Errorf("storage.New: create client: %w", err)
	}

	exists, err := mc.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("storage.New: check bucket: %w", err)
	}
	if !exists {
		if err := mc.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("storage.New: create bucket: %w", err)
		}
	}

	return &Client{
		mc:             mc,
		bucket:         cfg.Bucket,
		publicEndpoint: cfg.PublicEndpoint,
		accessKey:      cfg.AccessKey,
		secretKey:      cfg.SecretKey,
		useSSL:         cfg.UseSSL,
	}, nil
}

// Upload streams data to MinIO at the given key.
func (c *Client) Upload(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	_, err := c.mc.PutObject(ctx, c.bucket, key, r, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("storage.Upload key=%s: %w", key, err)
	}
	return nil
}

// Download fetches a file from MinIO and writes it to destPath on disk.
func (c *Client) Download(ctx context.Context, key string, destPath string) error {
	obj, err := c.mc.GetObject(ctx, c.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return fmt.Errorf("storage.Download key=%s: %w", key, err)
	}
	defer obj.Close()

	f, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("storage.Download create file=%s: %w", destPath, err)
	}
	defer f.Close()

	if _, err := io.Copy(f, obj); err != nil {
		return fmt.Errorf("storage.Download copy key=%s: %w", key, err)
	}
	return nil
}

// PresignURL generates a presigned GET URL valid for the given duration.
func (c *Client) PresignURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	mc := c.mc

	// If a public endpoint is provided, we must calculate the signature
	// AGAINST that endpoint, otherwise the 'Host' header in the signature
	// won't match what the browser sends (e.g. minio:9000 vs localhost:9000).
	if c.publicEndpoint != "" {
		var err error
		mc, err = minio.New(c.publicEndpoint, &minio.Options{
			Creds:  credentials.NewStaticV4(c.accessKey, c.secretKey, ""),
			Secure: c.useSSL,
			Region: "us-east-1",
		})
		if err != nil {
			return "", fmt.Errorf("storage.PresignURL: create public client: %w", err)
		}
	}

	u, err := mc.PresignedGetObject(ctx, c.bucket, key, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("storage.PresignURL key=%s: %w", key, err)
	}

	return u.String(), nil
}

// UploadFile is a convenience method that opens a local file and uploads it.
func (c *Client) UploadFile(ctx context.Context, key string, filePath string, contentType string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("storage.UploadFile open=%s: %w", filePath, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("storage.UploadFile stat=%s: %w", filePath, err)
	}

	return c.Upload(ctx, key, f, info.Size(), contentType)
}
