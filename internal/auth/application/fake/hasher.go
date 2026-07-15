package fake

type Hasher struct {
	Prefix string
}

func NewHasher() *Hasher {
	return &Hasher{Prefix: "hash:"}
}

func (h *Hasher) Hash(plain string) (string, error) {
	return h.Prefix + plain, nil
}

func (h *Hasher) Verify(hash, plain string) bool {
	return hash == h.Prefix+plain
}
