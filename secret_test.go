package kv

import "testing"

func TestSecretPrepare(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		version, wantVersion int
		pathValid            bool
		want                 error
	}{
		{name: "default", pathValid: true, wantVersion: 1},
		{name: "explicit", version: 7, wantVersion: 7, pathValid: true},
		{name: "invalid path", version: 1, wantVersion: 1, want: ErrInvalidSecretPath},
		{name: "negative version", version: -1, wantVersion: -1, pathValid: true, want: ErrInvalidSecretVersion},
	} {
		t.Run(tc.name, func(t *testing.T) {
			secret := Secret{Path: "selected-path", Version: tc.version}
			err := secret.prepareWithPath(pathValidation{pathValid: func(path string) bool {
				if path != secret.Path {
					t.Fatal("path validator received a different path")
				}

				return tc.pathValid
			}})
			if err != tc.want || secret.Version != tc.wantVersion || secret.Path != "selected-path" {
				t.Fatalf(
					"prepared secret: %+v error=%v",
					secret,
					err,
				)
			}
		})
	}
}

func TestSecretValidateDoesNotDefaultVersion(t *testing.T) {
	err := (Secret{Path: "path"}).validateWithPath(pathValidation{pathValid: func(string) bool {
		return true
	}})
	if err != ErrInvalidSecretVersion {
		t.Fatalf("zero version validation: %v", err)
	}
}
