package server

import (
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/alecthomas/assert/v2"
	"github.com/sunesimonsen/notes-viewer/notes"
)

func setupSharedNoteTestServer(t *testing.T) *Server {
	t.Helper()
	s := setupTestServer(t, false)
	s.store = notes.FSStore{FS: fstest.MapFS{
		"20230504T162825--shared-note__shared.md":           &fstest.MapFile{Data: []byte("# Shared note\n\nPublic content")},
		"20230504T162826--private-note.md":                  &fstest.MapFile{Data: []byte("# Private note\n\nSecret content")},
		"20230504T162827--mixed-tags-note__draft_shared.md": &fstest.MapFile{Data: []byte("# Mixed tags note\n\nShared with other tags")},
	}}
	return s
}

func TestSharedNoteHandler(t *testing.T) {
	s := setupSharedNoteTestServer(t)

	t.Run("renders shared notes without authentication", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/shared/note/20230504T162825", "")

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Contains(t, rr.Body.String(), "Shared note")
		assert.Contains(t, rr.Body.String(), "Public content")
	})

	t.Run("renders notes where shared is one tag among others", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/shared/note/20230504T162827", "")

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Contains(t, rr.Body.String(), "Mixed tags note")
		assert.Contains(t, rr.Body.String(), "Shared with other tags")
	})

	t.Run("returns 404 for notes without the shared tag", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/shared/note/20230504T162826", "")

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("does not leak private note content in the 404 page", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/shared/note/20230504T162826", "")

		assert.Equal(t, http.StatusNotFound, rr.Code)
		assert.NotContains(t, rr.Body.String(), "Private note")
		assert.NotContains(t, rr.Body.String(), "Secret content")
	})

	t.Run("does not leak private note titles when sharing a partial id", func(t *testing.T) {
		// A search for a shared id prefix must never render private notes.
		rr := performRequest(s, http.MethodGet, "/shared/note/20230504T1628", "")

		assert.Equal(t, http.StatusNotFound, rr.Code)
		assert.NotContains(t, rr.Body.String(), "Private note")
	})

	t.Run("returns 404 for unknown note ids", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/shared/note/20230504T162899", "")

		assert.Equal(t, http.StatusNotFound, rr.Code)
	})

	t.Run("returns 404 page matching the site layout", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/shared/note/20230504T162899", "")

		assert.Equal(t, http.StatusNotFound, rr.Code)
		assert.Contains(t, rr.Body.String(), "<html lang=\"en\"")
		assert.Contains(t, rr.Body.String(), "404")
	})

	t.Run("omits navigation and search from shared notes", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/shared/note/20230504T162825", "")

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.NotContains(t, rr.Body.String(), "search-dialog")
		assert.NotContains(t, rr.Body.String(), "Private note")
	})
}

func TestSharedNoteLink(t *testing.T) {
	s := setupTestServer(t, true)
	s.store = notes.FSStore{FS: fstest.MapFS{
		"20230504T162825--shared-note__shared.md": &fstest.MapFile{Data: []byte("# Shared note")},
		"20230504T162826--private-note.md":        &fstest.MapFile{Data: []byte("# Private note")},
	}}

	t.Run("shared notes link to the public version in the metadata", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/note/20230504T162825", "")

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.Contains(t, rr.Body.String(), `href="/shared/note/20230504T162825"`)
		assert.Contains(t, rr.Body.String(), "Shared")
	})

	t.Run("shared route does not render the shared link", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/shared/note/20230504T162825", "")

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.NotContains(t, rr.Body.String(), "/shared/note/")
		assert.NotContains(t, rr.Body.String(), `class="shared-link"`)
	})

	t.Run("private notes do not link to a shared version", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/note/20230504T162826", "")

		assert.Equal(t, http.StatusOK, rr.Code)
		assert.NotContains(t, rr.Body.String(), "/shared/note/")
	})
}

func TestSharedNotesAreNotBrowsable(t *testing.T) {
	s := setupSharedNoteTestServer(t)

	t.Run("regular note route still requires authentication", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/note/20230504T162825", "")

		assert.Equal(t, http.StatusSeeOther, rr.Code)
		assert.Equal(t, "/login", rr.Header().Get("Location"))
	})

	t.Run("shared note is not listed in the tag route without authentication", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/tag/shared", "")

		assert.Equal(t, http.StatusSeeOther, rr.Code)
		assert.Equal(t, "/login", rr.Header().Get("Location"))
	})
}

func TestNotFoundPage(t *testing.T) {
	s := setupSharedNoteTestServer(t)

	t.Run("unknown routes render the styled 404 page", func(t *testing.T) {
		rr := performRequest(s, http.MethodGet, "/no/such/route", "")

		assert.Equal(t, http.StatusNotFound, rr.Code)
		assert.Contains(t, rr.Body.String(), "404")
		assert.Contains(t, rr.Body.String(), "<html lang=\"en\"")
	})
}
