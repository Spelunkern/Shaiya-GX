package world

import (
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// All consumable Range/AttackTime buff references use the same native
// UseItemSkill -> BuffUser presentation, including commercial item skills.
func itemBuffSkill(d *db.ItemDef) *db.SkillDef {
	if d.Range == 0 || d.AttackTime == 0 {
		return nil
	}
	sk := db.MustDefs().EffectSkill(uint16(d.Range), d.AttackTime)
	if sk == nil || sk.TypeEffect != typeEffectBuff {
		return nil
	}
	return sk
}

// itemAttackSkill is the UseItemSkill route for a consumable whose
// Range/AttackTime name a TypeEffect 1 player skill, currently Snowball 44/147
// -> 193/1. The original UseItem packet stays bag/slot; the selected victim
// comes from the target watch, as the Movement Rune already does.
func itemAttackSkill(d *db.ItemDef) *db.SkillDef {
	if d.Range == 0 || d.AttackTime == 0 {
		return nil
	}
	sk := db.MustDefs().Skill(uint16(d.Range), d.AttackTime)
	if sk == nil || sk.TypeEffect != typeEffectAttack {
		return nil
	}
	return sk
}

func (s *Session) useItemAttackSkill(index int, def *db.ItemDef, sk *db.SkillDef) bool {
	ch := s.char
	if s.dead || ch.CurrentHP == 0 || s.cast != nil || s.dash != nil || s.cannotAct() || s.ridingVehicle() {
		return false
	}
	if !s.skillWeaponAllowed(sk) {
		s.sendSkillMessage(sk.SkillID, msgUnavailableEquipment)
		return false
	}
	if !s.skillReady(sk.SkillID) || !s.skillActionReady(sk, time.Now()) {
		s.sendSkillMessage(sk.SkillID, 215)
		return false
	}
	k := db.CharacterSkill{SkillID: sk.SkillID, Level: sk.SkillLevel}
	stats := s.stats()
	if sp, mp := s.skillCosts(sk, &stats); stats.CurrentMP < mp || stats.CurrentSP < sp {
		s.sendSkillMessage(sk.SkillID, proto.MsgCannotUseSkill)
		return false
	}
	target, userTarget, ok := s.itemAttackTarget()
	if !ok {
		s.sendSkillMessage(sk.SkillID, 317)
		return false
	}
	op := packet.SkillUse
	if userTarget {
		op = opUserSkillPvP
	}
	if s.safeZoneBlocksSkill(sk, op, target) {
		s.rejectSafeZoneSkill(k, false)
		return false
	}
	if userTarget {
		p := s.hostileUser(target)
		if p == nil {
			s.sendSkillMessage(sk.SkillID, 317)
			return false
		}
		if !s.userSkillReach(p, sk, false) {
			s.sendUserSkillRangeFailure(k, p)
			return false
		}
	} else {
		mob, found := MobByID(ch.MapID, target)
		if !found || mob.CurrentHP == 0 || mobFriendly(db.MustDefs().Mobs[mob.MobID], s.faction) {
			s.sendSkillMessage(sk.SkillID, 317)
			return false
		}
		if !s.mobSkillReach(&mob, sk, false) {
			s.sendMobSkillRangeFailure(k, &mob)
			return false
		}
	}
	res, err := s.consumeOne(index)
	if err != nil {
		s.log.Printf("GX Server World failed to consume item: %v", err)
		return false
	}
	s.persist()
	s.send(buildUseItemResult(ch.ID, &res), "0x050A use item")
	s.send(buildRemoveItem(&res, res.Count == 0), "0x0206 remove item")
	if userTarget {
		s.userSkillAttack(k, sk, target, nil, stats)
	} else {
		s.skillAttack(k, sk, target, nil, stats)
	}
	s.log.Printf("GX Server World item attack skill item=%d/%d skill_id=%d level=%d target=%d user=%t", def.Type, def.TypeID, sk.SkillID, sk.SkillLevel, target, userTarget)
	return true
}

func (s *Session) itemAttackTarget() (uint32, bool, bool) {
	switch s.effectWatchKind {
	case proto.TargetEffectMob:
		return s.effectWatchID, false, s.effectWatchID != 0
	case proto.TargetEffectUser:
		return s.effectWatchID, true, s.effectWatchID != 0 && s.effectWatchID != s.char.ID
	}
	return 0, false, false
}

func (s *Session) announceItemSkill(sk *db.SkillDef) {
	now := time.Now()
	s.lastActionAt = now
	s.reserveBasicAttack(now, s.speeds().attack)
	s.lastSkillID = 0
	s.pendingSkill = nil
	s.commitAttackStop(now)
	s.broadcastNear(buildSkillUseResult(packet.SkillUseNoTarget, 0, s.char.ID, s.char.ID, sk.SkillID, sk.SkillLevel, 0, 0, 0), "item skill release", true)
}

// Native ItemUse special 50: only the two arena maps, after half a level.
func (s *Session) canUseExpReset() bool {
	if s.char.MapID != 18 && s.char.MapID != 30 {
		return false
	}
	prev, next := expBounds(s.char)
	return next > prev && uint64(s.char.Exp) >= (uint64(prev)+uint64(next))/2
}
