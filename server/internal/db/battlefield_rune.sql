-- A hidden, self-applied, one-hour buff that persists through death.
INSERT INTO PS_GameDefs_Skills (
    SkillID, SkillLevel, SkillName, Country, Attackfighter, Defensefighter, Patrolrogue,
    Shootrogue, Attackmage, Defensemage, PrevSkillID, ReqLevel, Grow, SkillPoint, TypeShow,
    TypeAttack, TypeEffect, TypeDetail, NeedWeapon1, NeedWeapon2, NeedWeapon3, NeedWeapon4,
    NeedWeapon5, NeedWeapon6, NeedWeapon7, NeedWeapon8, NeedWeapon9, NeedWeapon10,
    NeedWeapon11, NeedWeapon12, NeedWeapon13, NeedWeapon14, NeedWeapon15, Shield, SP, MP,
    ReadyTime, ResetTime, AttackRange, StateType, AttrType, Disable, SuccessType,
    SuccessValue, TargetType, ApplyRange, MultiAttack, KeepTime, Weapon1, Weapon2,
    Weaponvalue, Bag, Arrow, DamageType, DamageHP, DamageSP, DamageMP, TimeDamageType,
    TimeDamageHP, TimeDamageSP, TimeDamageMP, AddDamageHP, AddDamageSP, AddDamageMP,
    AbilityType1, AbilityValue1, AbilityType2, AbilityValue2, AbilityType3, AbilityValue3,
    HealHP, HealSP, HealMP, TimeHealHP, TimeHealSP, TimeHealMP, DefenceType, DefenceValue,
    LimitHP, FixRange, ChangeType, ChangeLevel
)
SELECT
    327, 1, 'Battlefield Rune (1 Hour)', 6, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 4, 82, 0, 0,
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 100, 2, 0, 0, 1, 0,
    0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 48, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    0, 1, 0, 0
WHERE NOT EXISTS (SELECT 1 FROM PS_GameDefs_Skills WHERE SkillID=327);

-- Promote the unused native slot, or create it on catalogs without placeholders.
UPDATE PS_GameDefs_Items
SET ItemName='Battlefield Rune (1 Hour)', Country=6, Range=327, AttackTime=1, Count=255
WHERE ItemID=100255 AND ItemName='???177' AND Range=0 AND AttackTime=0 AND Special=0;
INSERT INTO PS_GameDefs_Items (
    ItemID, ItemName, Type, TypeID, Reqlevel, Country, Attackfighter, Defensefighter,
    Patrolrogue, Shootrogue, Attackmage, Defensemage, Grow, ReqStr, ReqDex, ReqRec, ReqInt,
    ReqWis, Reqluc, ReqVg, ReqOg, ReqIg, Range, AttackTime, Attrib, Special, Slot, Quality,
    Effect1, Effect2, Effect3, Effect4, ConstHP, ConstSP, ConstMP, ConstStr, ConstDex,
    ConstRec, ConstInt, ConstWis, ConstLuc, Speed, Exp, Buy, Sell, Grade, "Drop", Server, Count
)
SELECT
    100255, 'Battlefield Rune (1 Hour)', 100, 255, 0, 6, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    0, 0, 0, 0, 327, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
    0, 255
WHERE NOT EXISTS (SELECT 1 FROM PS_GameDefs_Items WHERE ItemID=100255);

INSERT INTO PS_GameDefs_ProductList (RowID, ProductName, ProductCode, BuyCost, ItemID1, ItemCount1)
SELECT (SELECT COALESCE(MAX(RowID),0)+1 FROM PS_GameDefs_ProductList),
       'Battlefield Rune (1 Hour)', 'GX_BattlefieldRune', 0, 100255, 1
WHERE NOT EXISTS (SELECT 1 FROM PS_GameDefs_ProductList WHERE ProductCode='GX_BattlefieldRune')
  AND EXISTS (SELECT 1 FROM PS_GameDefs_Items WHERE ItemID=100255 AND Range=327 AND AttackTime=1)
  AND EXISTS (SELECT 1 FROM PS_GameDefs_Skills WHERE SkillID=327 AND SkillLevel=1 AND AbilityType1=48);
