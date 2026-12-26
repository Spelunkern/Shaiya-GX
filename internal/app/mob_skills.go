package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

// Native 0x57add0/0x579b80/0x57a2c0 look up level one and use impact
// sequence two for monster recipients. Wire level 100 is a marker, not rank 100.
func (a *App) startMobSkillEffects(r proto.SkillResult, startsCast bool) {
	if a.wv == nil || r.Result > 4 {
		return
	}
	if startsCast {
		if mob := a.trackMob(a.state.Entities[r.Source]); mob != nil && !mob.entity.Dead {
			a.loadMobActor(mob)
			if mob.actor != nil {
				a.playMobAttack(mob, r.Target, mob.actor.AttackAction(r.AttackSlot))
			}
		}
	}
	if source := a.state.Entities[r.Source]; source != nil && source.Kind == game.KindMob && !a.clientSettings().MobEffects {
		return
	}
	d, ok := a.skillDefinition(r.ID, 100)
	if r.Result == 4 {
		a.startMobAreaEffects(r, d)
		return
	}
	// A miss still shows the NPC spell; damage comes from the result packet.
	if !ok || d.Effect == 0 || (r.Result > 1 && r.Result != 3) {
		return
	}
	target := r.Target
	if d.Effect == 2 || d.Effect == 4 {
		target = r.Source
	}
	impact, sound := mobSkillImpact(d, startsCast)
	if flight := mobSkillFlight(d, startsCast); flight != "" {
		// Level picks the effect sequence: two, as the impact below.
		visual := r
		visual.ID, visual.Level = d.VisualCode, 3
		a.startSkillProjectile(visual, flight, impact, sound, false)
		return
	}
	a.playEntitySound(target, sound)
	if impact != "" {
		a.startSkillImpact(r.Source, target, impact, 2)
	}
	if d.Effect != 2 && d.Effect != 3 && d.Effect != 4 {
		visual := r
		visual.Level = 1
		visual.ID = d.VisualCode
		if file, sequence := skillSecondaryLibrary(visual, d); file != "" && file != impact {
			a.startSkillImpact(r.Source, target, file, sequence)
		}
	}
}

// mobShowerSkill: 0x57afd9 gives a monster's own shower to Meteor 68,
// Hailstorm 53 and Blizzard 71, when the spell is centred on its target.
func mobShowerSkill(d sdata.Skill) bool {
	switch d.VisualCode {
	case 53, 68, 71:
		return d.Target == 7
	}
	return false
}

// startMobAreaEffects plays the announcement (result 4) of an area spell,
// sent once before its victims: the shower on the selected target, the
// caster's own effect for spells centred on it, else the target's.
func (a *App) startMobAreaEffects(r proto.SkillResult, d sdata.Skill) {
	if d.Effect == 2 || d.Effect == 4 {
		return
	}
	id := d.VisualCode
	visual := r
	visual.ID, visual.Level = id, 1
	if mobShowerSkill(d) {
		a.playEntitySound(r.Target, effect.AreaSound(id))
		if file := effect.AreaLibrary(id); file != "" {
			a.startSkillAreaShower(visual, d, file)
		}
		return
	}
	target := r.Target
	if d.Target == 6 || d.Target == 2 {
		target = r.Source
	}
	a.playEntitySound(target, effect.TargetSound(id))
	impact := effect.ImpactLibrary(id)
	if impact != "" {
		a.startSkillImpact(r.Source, target, impact, 2)
	}
	if target == r.Source {
		if file, sequence := skillSecondaryLibrary(visual, d); file != "" && file != impact {
			a.startSkillImpact(r.Source, target, file, sequence)
		}
	}
}

// mobSkillFlight is the 0x57b47a / 0x57a0ea projectile: the first packet of a
// cast flies its 0x576c00 recipe and lands the impact on arrival.
func mobSkillFlight(d sdata.Skill, startsCast bool) string {
	if !startsCast || d.Effect == 2 || d.Effect == 4 {
		return ""
	}
	return effect.ProjectileLibrary(d.VisualCode)
}

// 0x060b/0x060c play the target selector. The 0x060d recipient handler
// (0x57a2c0) tries the area selector only when the target recipe is absent
// and the effect is not a debuff. Weather showers take their separate route.
func mobSkillImpact(d sdata.Skill, startsCast bool) (library, sound string) {
	id := d.VisualCode
	library = effect.ImpactLibrary(id)
	if library != "" || startsCast || d.Effect == 3 {
		return library, effect.TargetSound(id)
	}
	switch id {
	case 53, 68, 71:
		return "", ""
	}
	return effect.AreaLibrary(id), effect.AreaSound(id)
}
