-- The Craftname enchant pair is the plain level (1-20) for every item. Armor
-- and other non-weapon equipment used to store 50 + level; 50 meant level 0.
-- Weapons (types 1-15 and 45-65) already used the plain level.
UPDATE PS_GameData_CharItems SET Craftname =
	substr(Craftname,1,18) || printf('%02d', CAST(substr(Craftname,19,2) AS INTEGER)-50) || substr(Craftname,21)
WHERE length(rtrim(Craftname))=20 AND rtrim(Craftname) NOT GLOB '*[^0-9]*'
  AND CAST(substr(Craftname,19,2) AS INTEGER) BETWEEN 50 AND 99
  AND Type NOT BETWEEN 1 AND 15 AND Type NOT BETWEEN 45 AND 65;
UPDATE PS_GameData_UserStoredItems SET Craftname =
	substr(Craftname,1,18) || printf('%02d', CAST(substr(Craftname,19,2) AS INTEGER)-50) || substr(Craftname,21)
WHERE length(rtrim(Craftname))=20 AND rtrim(Craftname) NOT GLOB '*[^0-9]*'
  AND CAST(substr(Craftname,19,2) AS INTEGER) BETWEEN 50 AND 99
  AND Type NOT BETWEEN 1 AND 15 AND Type NOT BETWEEN 45 AND 65;
UPDATE PS_GameData_GuildStoredItems SET Craftname =
	substr(Craftname,1,18) || printf('%02d', CAST(substr(Craftname,19,2) AS INTEGER)-50) || substr(Craftname,21)
WHERE length(rtrim(Craftname))=20 AND rtrim(Craftname) NOT GLOB '*[^0-9]*'
  AND CAST(substr(Craftname,19,2) AS INTEGER) BETWEEN 50 AND 99
  AND Type NOT BETWEEN 1 AND 15 AND Type NOT BETWEEN 45 AND 65;
UPDATE PS_GameDefs_BaseItemsDefs SET Craftname =
	substr(Craftname,1,18) || printf('%02d', CAST(substr(Craftname,19,2) AS INTEGER)-50) || substr(Craftname,21)
WHERE length(rtrim(Craftname))=20 AND rtrim(Craftname) NOT GLOB '*[^0-9]*'
  AND CAST(substr(Craftname,19,2) AS INTEGER) BETWEEN 50 AND 99
  AND Type NOT BETWEEN 1 AND 15 AND Type NOT BETWEEN 45 AND 65;
-- Auction listings keep the item as JSON.
UPDATE GX_Auctions SET Item = CAST(json_set(CAST(Item AS TEXT), '$.CraftName',
	substr(json_extract(CAST(Item AS TEXT), '$.CraftName'),1,18) ||
	printf('%02d', CAST(substr(json_extract(CAST(Item AS TEXT), '$.CraftName'),19,2) AS INTEGER)-50)) AS BLOB)
WHERE length(json_extract(CAST(Item AS TEXT), '$.CraftName'))=20
  AND json_extract(CAST(Item AS TEXT), '$.CraftName') NOT GLOB '*[^0-9]*'
  AND CAST(substr(json_extract(CAST(Item AS TEXT), '$.CraftName'),19,2) AS INTEGER) BETWEEN 50 AND 99
  AND json_extract(CAST(Item AS TEXT), '$.Type') NOT BETWEEN 1 AND 15
  AND json_extract(CAST(Item AS TEXT), '$.Type') NOT BETWEEN 45 AND 65;
