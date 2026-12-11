package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type playerFeedback struct {
	id    uint32
	mapID uint16
	kind  uint8
	pos   render.V3
}

func (a *App) queuePlayerFeedback(id uint32, kind uint8) {
	if id == 0 || a.state == nil || a.state.Phase != game.PhaseInWorld {
		return
	}
	if kind == proto.PlayerSpawnFeedback && id == a.state.SelfID && a.gmMapArrival.at.ID == id && a.gmMapArrival.at.MapID == a.state.MapID {
		return
	}
	var pos render.V3
	if id != a.state.SelfID {
		e := a.state.Entities[id]
		if e == nil || e.Kind != game.KindUser {
			return
		}
		pos = render.V3{e.X, e.Y, e.Z}
	}
	if len(a.playerFeedback) >= 32 {
		return
	}
	a.playerFeedback = append(a.playerFeedback, playerFeedback{id: id, mapID: a.state.MapID, kind: kind, pos: pos})
}

func (a *App) confirmedPlayerFeedback(p []byte, previousLevel uint16) {
	switch proto.Op(p) {
	case proto.CharacterEnteredMap:
		if r, err := proto.DecodeUserEnter(p); err == nil && r.ID == a.state.SelfID && r.Marker != 0 {
			a.queuePlayerFeedback(r.ID, proto.PlayerSpawnFeedback)
		}
	case proto.LevelUpSelf, proto.LevelUpOther:
		r := proto.NewReader(p)
		id, level := r.U32(), r.U16()
		// GM point updates reuse 0508 without increasing the level.
		if id != a.state.SelfID || level > previousLevel {
			a.queuePlayerFeedback(id, proto.PlayerLevelFeedback)
		}
	case proto.LearnNewSkill:
		if a.state.LastLearn.Result == 0 {
			a.queuePlayerFeedback(a.state.SelfID, proto.PlayerSkillFeedback)
		}
	}
}

// Flush after the destination scene and actor positions are ready.
func (a *App) updatePlayerFeedback() {
	// The loading screen covers the world while it streams: hold every cue so
	// the effect plays in view instead of finishing behind the picture.
	if a.loading.active {
		return
	}
	kept := a.playerFeedback[:0]
	for _, cue := range a.playerFeedback {
		if cue.mapID != a.wv.mapID {
			// Destination scene not built yet: keep the cue for it. Cues for
			// a map we have already left are stale.
			if cue.mapID == a.state.MapID {
				kept = append(kept, cue)
			}
			continue
		}
		pos, ok := a.effectPosition(cue.id)
		if !ok {
			continue
		}
		var file, sound string
		sequence := 0
		switch cue.kind {
		case proto.PlayerSpawnFeedback:
			file = "Effect/Start.EFT"
		case proto.PlayerSkillFeedback:
			file, sound = "Effect/Up.EFT", "ui_skillnew001.wav"
		case proto.PlayerLevelFeedback:
			file, sound = "Effect/LevelUp.EFT", "ch_levup001.wav"
			if cue.id == a.state.SelfID {
				sequence = int(a.state.Faction.Faction)
			} else if e := a.state.Entities[cue.id]; e.Shape != nil {
				sequence = int(e.Shape.Faction)
			} else {
				continue
			}
		}
		// A level up often arrives with an area kill's worth of sounds and
		// effects (Wind Spin), so it does not give way to them.
		level := cue.kind == proto.PlayerLevelFeedback
		a.playSoundAt(sound, pos[0], pos[2], 10, level)
		if !level && len(a.wv.impacts) >= 32 {
			continue
		}
		if effect := a.loadSkillEffect(file, sequence); effect != nil {
			impact := skillImpact{source: cue.id, target: cue.id, instance: effect, authoredLifetime: true}
			if cue.kind == proto.PlayerSpawnFeedback {
				if cue.id != a.state.SelfID {
					pos = cue.pos
				}
				matrix := render.Identity()
				matrix[12], matrix[13], matrix[14] = pos[0], pos[1], pos[2]
				impact.fixedWorld = &matrix
			}
			a.wv.impacts = append(a.wv.impacts, impact)
		}
	}
	a.playerFeedback = kept
}
