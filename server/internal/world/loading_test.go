package world

import "testing"

func TestLoadingCharacterIsUnseenAndSafe(t *testing.T) {
	viewer, gm, loading := &ConnectedPlayer{}, &ConnectedPlayer{IsAdmin: true}, &ConnectedPlayer{}
	s := &Session{player: loading}
	loading.loading.Store(true)
	if viewer.canSee(loading) || gm.canSee(loading) || !loading.canSee(loading) || !s.invulnerable() {
		t.Fatal("a loading character is seen or can be hurt")
	}
	loading.loading.Store(false)
	if !viewer.canSee(loading) || s.invulnerable() {
		t.Fatal("the loading state outlived the screen")
	}
}
