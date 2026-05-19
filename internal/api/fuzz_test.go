package api

import "testing"

func FuzzParseIDFromPath(f *testing.F) {
	f.Add("/api/users/12", "/api/users/")
	f.Add("/api/users/", "/api/users/")
	f.Add("/api/users/abc", "/api/users/")
	f.Add("/api/users/1/2", "/api/users/")
	f.Fuzz(func(t *testing.T, path, prefix string) {
		_, _ = parseIDFromPath(path, prefix)
	})
}
