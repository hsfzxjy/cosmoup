package cache

type BytesCounter struct {
	Bytes int64
}

func (c *BytesCounter) Write(p []byte) (n int, err error) {
	c.Bytes += int64(len(p))
	return len(p), nil
}
