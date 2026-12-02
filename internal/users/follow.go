package users

import (
	"errors"
	"net/http"
	"uuid"

	"github.com/Van-sh/murmur/internal/platform/httpx"
	"github.com/jackc/pgx/v5"
)

// target finds the user named in the path, or answers 404.
func (h *Handler) target(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	var id uuid.UUID
	err := h.db.QueryRow(r.Context(),
		`select id from users where handle = $1`,
		r.PathValue("handle")).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Error(w, http.StatusNotFound, "no such user")
		return uuid.Nil(), false
	}
	if err != nil {
		httpx.ServerError(w, r, err)
		return uuid.Nil(), false
	}

	return id, true
}

// Follow makes the caller follow the user in the path. Doing it twice is fine.
func (h *Handler) Follow(w http.ResponseWriter, r *http.Request) {
	followee, ok := h.target(w, r)
	if !ok {
		return
	}

	follower := ID(r.Context())
	if follower == followee {
		httpx.Error(w, http.StatusBadRequest, "you can't follow yourself")
		return
	}

	_, err := h.db.Exec(r.Context(),
		`insert into follows (follower_id, followee_id) values ($1, $2)
on conflict do nothing`,
		follower, followee)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Unfollow undoes a follow. Unfollowing someone you don't follow is fine too.
func (h *Handler) Unfollow(w http.ResponseWriter, r *http.Request) {
	followee, ok := h.target(w, r)
	if !ok {
		return
	}

	_, err := h.db.Exec(r.Context(),
		`delete from follows where follower_id = $1 and followee_id = $2`,
		ID(r.Context()), followee)
	if err != nil {
		httpx.ServerError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
