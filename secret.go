package kv

const DefaultSecretVersion = 1

type Secret struct {
	Path    string
	Version int
}

func (s *Secret) prepare() error {
	return s.prepareWithPath(pathValidation{pathValid: validPath})
}

func (s *Secret) prepareWithPath(deps pathValidation) error {
	if s.Version == 0 {
		s.Version = DefaultSecretVersion
	}

	return s.validateWithPath(deps)
}

func (s Secret) validate() error {
	return s.validateWithPath(pathValidation{pathValid: validPath})
}

func (s Secret) validateWithPath(deps pathValidation) error {
	if !deps.pathValid(s.Path) {
		return ErrInvalidSecretPath
	}

	if s.Version < DefaultSecretVersion {
		return ErrInvalidSecretVersion
	}

	return nil
}
