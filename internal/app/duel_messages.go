package app

import (
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
)

// duelWarnRange is the distance from the center past which Game.exe warns
// (0x4221e0); the server ends the duel at 40.
const duelWarnRange = 35

// duelRows are the EP5.4 duel messages and the GX row used by data whose
// sysmsg table predates them.
var duelRows = map[int]int{
	5307: 12412, 5308: 12413, 5309: 12414, 5310: 12415, 5311: 12416, 5312: 12417, 5313: 12418, 5314: 12419,
	5315: 12420, 5325: 12421, 5326: 12422, 5327: 12423, 5328: 12424, 5329: 12425, 5334: 12426, 5336: 12427,
	5316: 12428, 5317: 12429, 5332: 12430, 5333: 12431, 5337: 12432, 5338: 12433, 5340: 12434, 5341: 12435,
	5342: 12436, 5343: 12437, 5344: 12438, 5345: 12439,
}

func (a *App) duelSay(style uint8, native int, values map[string]string) {
	if a.msg.Lookup(native) == "" {
		native = duelRows[native]
	}
	a.systemMessage(style, native, values)
}

func (a *App) duelPlayerName(id uint32) string {
	if id == a.state.SelfID {
		if a.state.Self.Shape != nil {
			return a.state.Self.Shape.Name
		}
	} else if e := a.state.Entities[id]; e != nil && e.Shape != nil && e.Shape.Name != "" {
		return e.Shape.Name
	}
	return a.msg.Format(12296, map[string]string{"v": fmt.Sprint(id)})
}

// duelAnnounce follows the native handlers of 0x2401-0x2406.
func (a *App) duelAnnounce(op proto.Opcode) {
	d := &a.state.Duel
	player := func(id uint32) map[string]string { return map[string]string{"p": a.duelPlayerName(id)} }
	switch op {
	case proto.DuelRequest:
		from, to := a.state.SelfID, d.Opponent
		if d.Phase == game.DuelIncoming {
			from, to = to, from
		}
		a.duelSay(7, 5325, map[string]string{"p": a.duelPlayerName(from), "t": a.duelPlayerName(to)})
	case proto.DuelAnswer: // 0x565044
		id := d.Result.Player
		switch d.Result.Result {
		case 0:
			a.duelSay(7, 5326, player(id))
		case 1:
			a.duelSay(7, 5307, map[string]string{"t": a.duelPlayerName(id)})
		case 2:
			a.duelSay(7, 5327, player(id))
		case 3:
			a.duelSay(7, 5328, nil)
		case 4:
			a.duelSay(7, 5334, player(id))
		}
	case proto.DuelStart:
		a.duelSay(0, 5311, nil)
	case proto.DuelResult: // 0x4226b5
		switch d.Outcome {
		case 1:
			a.duelSay(7, 5310, player(a.state.SelfID))
		case 2:
			a.duelSay(7, 5310, player(d.Opponent))
		case 3:
			a.duelSay(7, 5312, nil)
		}
	case proto.DuelEnd: // 0x562b55
		id, self := d.Result.Player, d.Result.Player == a.state.SelfID
		switch d.Result.Result {
		case 0:
			a.duelSay(7, 5313, player(id))
		case 1:
			if self {
				a.duelSay(7, 5314, nil)
			} else {
				a.duelSay(7, 5336, player(id))
			}
		case 2:
			winner := a.state.SelfID
			if self {
				winner = d.Opponent
			} else {
				a.duelSay(7, 5315, player(id))
			}
			a.duelSay(7, 5310, player(winner))
		case 3:
			a.duelSay(7, 5329, nil)
		}
	}
}

// tickDuelMessages counts the start down and warns once per excursion
// towards the edge of the duel area.
func (a *App) tickDuelMessages() {
	if a.state == nil {
		return
	}
	d, v := &a.state.Duel, &a.duel
	if d.Phase != game.DuelCounting && d.Phase != game.DuelFighting {
		a.endDuelEffect(&v.effect)
	}
	if g := a.state.GuildDuel.Phase; g != game.DuelCounting && g != game.DuelFighting {
		a.endDuelEffect(&v.guildEffect)
	}
	g := &a.state.GuildDuel
	if d.Phase == game.DuelCounting || g.Phase == game.DuelCounting {
		if left := int(math.Ceil(v.countdownUntil - a.clock)); left > 0 && left != v.countdownSaid {
			v.countdownSaid = left
			a.duelSay(0, 5308, map[string]string{"v": fmt.Sprint(left)})
		}
	}
	cx, cz, inside := d.CenterX, d.CenterZ, d.Phase == game.DuelCounting || d.Phase == game.DuelFighting
	if g.Active {
		cx, cz, inside = g.CenterX, g.CenterZ, true
	}
	far := inside && math.Hypot(float64(a.state.Self.X-cx), float64(a.state.Self.Z-cz)) > duelWarnRange
	if far && !v.warned {
		a.duelSay(7, 5309, nil)
	}
	v.warned = far
}

// duelMusicActive: the original plays bgm_vs from the countdown to the end.
func (a *App) duelMusicActive() bool {
	if a.state == nil {
		return false
	}
	d := a.state.Duel.Phase
	return d == game.DuelCounting || d == game.DuelFighting || a.state.GuildDuel.Active
}

// startDuelEffect is 0x422870: the file's last sequence on the ground at the
// duel center, from the start of the countdown.
func (a *App) startDuelEffect(file string, x, z float32) *scene.Effect {
	if a.wv == nil || a.wv.world == nil || a.assets == nil {
		return nil
	}
	fx := a.loadSkillEffect(file, 0) // each file holds one sequence
	if fx == nil {
		return nil
	}
	y := a.wv.world.Height(x, z)
	if math.Abs(float64(y-a.state.Self.Y)) > 10 { // inside a dungeon the terrain is elsewhere
		y = a.state.Self.Y
	}
	m := render.Identity()
	m[12], m[13], m[14] = x, y, z
	fx.SetTransform(m)
	a.wv.impacts = append(a.wv.impacts, skillImpact{instance: fx, fixedWorld: &m, authoredLifetime: true})
	return fx
}

// endDuelEffect removes a duel's marker, which would otherwise loop forever.
func (a *App) endDuelEffect(fx **scene.Effect) {
	if *fx == nil || a.wv == nil {
		*fx = nil
		return
	}
	kept := a.wv.impacts[:0]
	for _, impact := range a.wv.impacts {
		if impact.instance != *fx {
			kept = append(kept, impact)
		}
	}
	clear(a.wv.impacts[len(kept):])
	a.wv.impacts, *fx = kept, nil
}
