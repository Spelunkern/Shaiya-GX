package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

func TestRemoteEffectsSelectNearestAndKeepPersonalEffects(t *testing.T) {
	a := inputApp()
	a.state.SelfID = 1
	a.gameMenu.Settings.SkillEffects, a.gameMenu.Settings.OtherSkillEffects = true, true
	b := &a.wv.remoteEffects
	b.active = true
	b.effects = make(map[*scene.Effect]bool)
	b.projectiles = make([]bool, 2)
	var instances [200]*scene.Effect
	// Offer the farthest eligible effects first, plus an effect outside range.
	for i := len(instances) - 1; i >= 0; i-- {
		instance := &scene.Effect{}
		instances[i] = instance
		b.offer(render.V3{float32(i) / 10, 0, 0}, remoteEffectCandidate{effect: instance, projectile: -1}, 0)
	}
	far := &scene.Effect{Origin: render.V3{remoteEffectRange + 1, 0, 0}}
	b.offer(far.Origin, remoteEffectCandidate{effect: far, projectile: -1}, 0)
	b.offer(render.V3{}, remoteEffectCandidate{effect: instances[0], projectile: -1}, 0)
	b.offer(render.V3{0, 0, .25}, remoteEffectCandidate{projectile: 0}, 0)
	if len(b.effects) != len(instances) || !b.projectiles[0] || b.effects[far] ||
		!b.effects[instances[len(instances)-1]] {
		t.Fatal("budget did not select the nearest unique effects and projectile")
	}
	a.queueWorldEffect(2, far)
	a.queueWorldEffect(1, far)
	if visible := a.wv.visibleEffects; len(visible) != 1 || visible[0] != far {
		t.Fatal("personal effect failed to bypass the distance limit")
	}
	if !a.projectileEffectVisible(1, 1) || a.projectileEffectVisible(1, 2) {
		t.Fatal("personal projectile incorrectly used the remote distance limit")
	}
}

func TestRemoteEffectsRejectOffscreenCandidates(t *testing.T) {
	b := remoteEffectSelection{frustum: render.ViewFrustum(render.Identity(), render.Identity()), effects: map[*scene.Effect]bool{}}
	off, on := &scene.Effect{}, &scene.Effect{}
	b.offer(render.V3{4, 0, .5}, remoteEffectCandidate{effect: off}, .1)
	b.offer(render.V3{0, 0, .5}, remoteEffectCandidate{effect: on}, .1)
	if len(b.effects) != 1 || !b.effects[on] {
		t.Fatalf("got %d effects, want only the visible one", len(b.effects))
	}
}
