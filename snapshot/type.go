package snapshot

type Type string

const (
	TypeFile  Type = "file"
	TypeRedis Type = "redis"
)

func (t Type) IsFile() bool {
	return t == TypeFile
}

func (t Type) IsRedis() bool {
	return t == TypeRedis
}

func (t Type) Validate() error {
	if !t.IsFile() && !t.IsRedis() {
		return ErrUnsupportedType
	}

	return nil
}
