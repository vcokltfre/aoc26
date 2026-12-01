package cache

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

func hashFileName(file string) string {
	h := sha256.New()
	h.Write([]byte(file))
	return fmt.Sprintf("%x", h.Sum(nil))
}

type Cache struct {
	dir string
}

func (c *Cache) Init() error {
	if c.dir == "" {
		d, err := os.UserCacheDir()
		if err != nil {
			return err
		}

		c.dir = filepath.Join(d, "aoc26")
	}

	if err := os.MkdirAll(c.dir, os.ModePerm); err != nil {
		return err
	}

	return nil
}

func (c *Cache) Get(file string) ([]byte, bool, error) {
	file = hashFileName(file)

	d, err := os.ReadFile(filepath.Join(c.dir, file))
	if os.IsNotExist(err) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	return d, true, nil
}

func (c *Cache) Set(file string, data []byte) error {
	file = hashFileName(file)

	return os.WriteFile(filepath.Join(c.dir, file), data, os.ModePerm)
}

func NewCache(dir string) *Cache {
	return &Cache{
		dir: dir,
	}
}
