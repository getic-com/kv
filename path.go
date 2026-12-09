package kv

func validPath(path string) bool {
	if len(path) == 0 {
		return false
	}

	prev := byte('/')

	for i := 0; i < len(path); i++ {
		c := path[i]

		switch {
		case c == '/':
			if prev == '/' {
				return false
			}
		case c >= 'a' && c <= 'z',
			c >= 'A' && c <= 'Z',
			c >= '0' && c <= '9',
			c == '-', c == '_':
		default:
			return false
		}

		prev = c
	}

	return prev != '/'
}
