package kv

const DefaultSecretVersion = 1

type Secret struct {
	Path    string
	Version int
}

func (s *Secret) prepare() error {
	return s.prepareWithPath(validPath)
}

func (s *Secret) prepareWithPath(pathValid func(string) bool) error {
	if s.Version == 0 {
		s.Version = DefaultSecretVersion
	}

	return s.validateWithPath(pathValid)
}

func (s Secret) validate() error {
	return s.validateWithPath(validPath)
}

func (s Secret) validateWithPath(pathValid func(string) bool) error {
	if !pathValid(s.Path) {
		return ErrInvalidSecretPath
	}

	if s.Version < DefaultSecretVersion {
		return ErrInvalidSecretVersion
	}

	return nil
}
