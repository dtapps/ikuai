package bbolt

import (
	"encoding/json"
	"fmt"

	bolt "go.etcd.io/bbolt"
)

const configBucket = "config"

// ConfigManager BoltDB 配置管理器
type ConfigManager struct {
	db *bolt.DB
}

// NewConfigManager 创建配置管理器
func NewConfigManager(db *bolt.DB) *ConfigManager {
	return &ConfigManager{db: db}
}

// Init 初始化配置 bucket
func (c *ConfigManager) Init() error {
	return c.db.Update(func(tx *bolt.Tx) error {
		_, err := tx.CreateBucketIfNotExists([]byte(configBucket))
		return err
	})
}

// Set 设置配置项
func (c *ConfigManager) Set(key string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal value failed: %w", err)
	}

	return c.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(configBucket))
		if b == nil {
			return fmt.Errorf("config bucket not found")
		}
		return b.Put([]byte(key), data)
	})
}

// Get 获取配置项
func (c *ConfigManager) Get(key string, dest any) error {
	return c.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(configBucket))
		if b == nil {
			return fmt.Errorf("config bucket not found")
		}

		data := b.Get([]byte(key))
		if data == nil {
			return fmt.Errorf("key not found: %s", key)
		}

		return json.Unmarshal(data, dest)
	})
}

// GetString 获取字符串配置
func (c *ConfigManager) GetString(key string) (string, error) {
	var value string
	err := c.Get(key, &value)
	return value, err
}

// GetInt 获取整数配置
func (c *ConfigManager) GetInt(key string) (int64, error) {
	var value int64
	err := c.Get(key, &value)
	return value, err
}

// GetBool 获取布尔配置
func (c *ConfigManager) GetBool(key string) (bool, error) {
	var value bool
	err := c.Get(key, &value)
	return value, err
}

// Delete 删除配置项
func (c *ConfigManager) Delete(key string) error {
	return c.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(configBucket))
		if b == nil {
			return fmt.Errorf("config bucket not found")
		}
		return b.Delete([]byte(key))
	})
}

// List 列出所有配置项
func (c *ConfigManager) List() (map[string]string, error) {
	result := make(map[string]string)

	err := c.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(configBucket))
		if b == nil {
			return nil
		}

		return b.ForEach(func(k, v []byte) error {
			result[string(k)] = string(v)
			return nil
		})
	})

	return result, err
}
