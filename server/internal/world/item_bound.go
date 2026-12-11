package world

import "github.com/Spelunkern/Shaiya-GX/server/internal/db"

// ReqOg values. A bound item cannot be dropped, traded, wagered, sold to
// players or stored in the guild bank; a character-bound one cannot enter the
// account warehouse either.
const characterBound = 2

func itemBound(it db.Item) uint8 {
	if d := db.MustDefs().Item(it.Type, it.TypeID); d != nil {
		return d.ReqOg
	}
	return 0
}
