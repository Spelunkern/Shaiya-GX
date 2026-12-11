-- Starter items carry their own placement and identity. Quality (durability)
-- is not used anywhere and is dropped. Bag/Slot stay NULL on converted rows,
-- which keeps the native placement they always had (their old Slot was ignored).
CREATE TABLE PS_GameDefs_BaseItemsDefs_GX (
	"RowID" INTEGER NOT NULL DEFAULT 0,
	"Family" INTEGER NOT NULL,
	"Job" INTEGER NOT NULL,
	"ItemID" INTEGER NOT NULL,
	"Type" INTEGER NOT NULL,
	"TypeID" INTEGER NOT NULL,
	"Count" INTEGER NOT NULL,
	"Bag" INTEGER,
	"Slot" INTEGER,
	"Gem1" INTEGER NOT NULL DEFAULT 0,
	"Gem2" INTEGER NOT NULL DEFAULT 0,
	"Gem3" INTEGER NOT NULL DEFAULT 0,
	"Gem4" INTEGER NOT NULL DEFAULT 0,
	"Gem5" INTEGER NOT NULL DEFAULT 0,
	"Gem6" INTEGER NOT NULL DEFAULT 0,
	"Craftname" TEXT COLLATE NOCASE
);
INSERT INTO PS_GameDefs_BaseItemsDefs_GX(RowID,Family,Job,ItemID,Type,TypeID,Count)
	SELECT RowID,Family,Job,ItemID,Type,TypeID,Count FROM PS_GameDefs_BaseItemsDefs;
DROP TABLE PS_GameDefs_BaseItemsDefs;
ALTER TABLE PS_GameDefs_BaseItemsDefs_GX RENAME TO PS_GameDefs_BaseItemsDefs;
CREATE TRIGGER "PS_GameDefs_BaseItemsDefs_identity" AFTER INSERT ON "PS_GameDefs_BaseItemsDefs" WHEN NEW."RowID"=0 BEGIN UPDATE "PS_GameDefs_BaseItemsDefs" SET "RowID"=(SELECT COALESCE(MAX("RowID"),0)+1 FROM "PS_GameDefs_BaseItemsDefs" WHERE _rowid_<>NEW._rowid_) WHERE _rowid_=NEW._rowid_; END;
