package s3

import (
	"errors"
	"os"
	"time"

	"github.com/ghodss/yaml"
)

// ConfigFile wraps a config from an S4 object
type ConfigFile struct {
	Bucket      string
	Key         string
	Config      any
	LastUpdated int64
	OnSuccess   func(*ConfigFile)
	OnError     func(*ConfigFile, error)
}

// Load downloads and parses the S3 config object
func (c *ConfigFile) Load() error {
	if c.Bucket == "" {
		return errors.New("bucket not provided")
	}
	if c.Key == "" {
		return errors.New("s3 key not provided")
	}
	obj, err := GetObject(c.Bucket, c.Key)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(obj, c.Config)
}

// GetConfig loads a config struct from an S3 object
func GetConfig(bucket, key string, config any) (*ConfigFile, error) {
	c := &ConfigFile{
		Bucket: bucket,
		Key:    key,
		Config: config,
	}
	err := c.Load()
	return c, err
}

// GetConfigFromEnv loads a config struct using bucket/object names from the
// environment
func GetConfigFromEnv(config any) (*ConfigFile, error) {
	bucket := os.Getenv("S3_BUCKET")
	key := os.Getenv("S3_KEY")
	return GetConfig(bucket, key, config)
}

// Autoreload enables reloading every $interval seconds
//
//revive:disable-next-line:cognitive-complexity
func (c *ConfigFile) Autoreload(delay int) {
	go func(c *ConfigFile, delay int) {
		for {
			nowSec := time.Now().Unix()
			if c.LastUpdated+int64(delay) < nowSec {
				if err := c.Load(); err == nil {
					if c.OnSuccess != nil {
						c.OnSuccess(c)
					}
					c.LastUpdated = time.Now().Unix()
				} else if c.OnError != nil {
					c.OnError(c, err)
				}
			}
			time.Sleep(time.Second)
		}
	}(c, delay)
}
