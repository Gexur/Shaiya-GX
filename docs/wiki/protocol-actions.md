# Protocol: Character actions and transport

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x0201`](#opcode-0201) | CharacterEnteredMap |
| [`0x0202`](#opcode-0202) | UserLeave |
| [`0x0204`](#opcode-0204) | ItemBagToBag |
| [`0x0205`](#opcode-0205) | AddItem |
| [`0x0206`](#opcode-0206) | RemoveItem |
| [`0x0207`](#opcode-0207) | ExpGain |
| [`0x0208`](#opcode-0208) | SetStatPoint |
| [`0x0209`](#opcode-0209) | LearnNewSkill |
| [`0x020A`](#opcode-020a) | CharacterEnteredPortal |
| [`0x020B`](#opcode-020b) | CharacterMapTeleport |
| [`0x020C`](#opcode-020c) | Gatekeeper |
| [`0x020E`](#opcode-020e) | UserKillCountUpdate |
| [`0x020F`](#opcode-020f) | CountryKillCount |
| [`0x0211`](#opcode-0211) | BlessInit |
| [`0x0212`](#opcode-0212) | AutoAttackStop |
| [`0x0213`](#opcode-0213) | SetMoney |
| [`0x0214`](#opcode-0214) | StatsReset |
| [`0x0216`](#opcode-0216) | UseVehicle |
| [`0x0217`](#opcode-0217) | VehicleCast |
| [`0x0218`](#opcode-0218) | PvPRewardStatus |
| [`0x0219`](#opcode-0219) | PvPRewardKill |
| [`0x021A`](#opcode-021a) | PvPRewardDeath |
| [`0x021C`](#opcode-021c) | VehicleLeave |
| [`0x021D`](#opcode-021d) | VehicleInvite |
| [`0x021E`](#opcode-021e) | VehicleAnswer |
| [`0x0225`](#opcode-0225) | TeleportSavePositionList |
| [`0x0226`](#opcode-0226) | ChangeAppearance |
| [`0x0228`](#opcode-0228) | ChangeSexDenied |

## Opcode 0201

**`0x0201` — CharacterEnteredMap**

The empty client request acknowledges a loaded map. The server form announces a character entering visibility with ID, entry marker, position, guild and vehicle fields.

Declarations: [packet.CharacterEnteredMap](../../server/internal/packet/packet.go#L38), [proto.CharacterEnteredMap](../../internal/proto/opcodes.go#L22).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L223)

**S→C serializers:** [buildCharacterEnteredMapGuild (server/internal/world/character.go)](../../server/internal/world/character.go#L487)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1311), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L10), [confirmedPlayerFeedback (internal/app/player_feedback.go)](../../internal/app/player_feedback.go#L37)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterEnteredMapGuild — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L487)

**Field operations in source order** — `w.U32(charID(ch))` → `w.U8(marker)` → `w.U16(0)` → `w.F32(x)` → `w.F32(y)` → `w.F32(z)` → `w.U32(guildID)` → `w.U32(0)`.

```go
func buildCharacterEnteredMapGuild(ch *db.Character, isAdmin, firstLoad bool, guildID uint32) []byte {
	marker := uint8(0)
	if isAdmin {
		marker = 2
	} else if firstLoad {
		marker = 1
	}
	x, y, z := charPos(ch)
	w := packet.New(packet.CharacterEnteredMap)
	w.U32(charID(ch))
	w.U8(marker)
	w.U16(0)
	w.F32(x)
	w.F32(y)
	w.F32(z)
	w.U32(guildID)
	w.U32(0) // vehicle id
	return w.MustFinish()
}
```

</details>

<details><summary>MapLoadedPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L69)

```go
func MapLoadedPacket() []byte { return NewWriter(CharacterEnteredMap).Bytes() }
```

</details>

<details><summary>DecodeUserEnter — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L241)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U16()` → `r.F32()` → `r.F32()` → `r.F32()` → `r.U32()` → `r.U32()`.

```go
func DecodeUserEnter(p []byte) (m UserEnter, err error) {
	r := NewReader(p)
	m.ID, m.Marker, m.Unk = r.U32(), r.U8(), r.U16()
	m.X, m.Y, m.Z = r.F32(), r.F32(), r.F32()
	m.GuildID, m.Vehicle = r.U32(), r.U32()
	return m, r.Err()
}
```

```go
type UserEnter struct {
	ID      uint32
	Marker  uint8 // 1 first load, 2 admin
	Unk     uint16
	X, Y, Z float32
	GuildID uint32
	Vehicle uint32
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:223</summary>

[Source branch](../../server/internal/world/dispatch.go#L223)

```go
case packet.CharacterEnteredMap:
		s.handleMapLoaded()
```

</details>

<details><summary>Apply — internal/game/state.go:1311</summary>

[Source branch](../../internal/game/state.go#L1311)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:10</summary>

[Source branch](../../internal/game/state_entities_packets.go#L10)

```go
case proto.CharacterEnteredMap:
		u, err := proto.DecodeUserEnter(p)
		if err != nil {
			return ev.packetError(err)
		}
		if u.ID == s.SelfID {
			s.Self.X, s.Self.Y, s.Self.Z = u.X, u.Y, u.Z
			s.Self.IsGM = u.Marker == 2
			if !s.Self.IsGM {
				s.GMTurbo = false
			}
			if s.Guild.ID != u.GuildID {
				s.Guild.ID, s.Guild.HouseServices = u.GuildID, nil
			}
			if info, ok := s.Guild.Directory[u.GuildID]; ok {
				s.Guild.Remark, s.Guild.RemarkKnown = info.Remark, true
			}
			s.Phase = PhaseInWorld
		} else {
			e := s.Entities[u.ID]
			if e == nil {
				e = &Entity{Kind: KindUser, ID: u.ID}
				s.Entities[u.ID] = e
			}
			e.X, e.Y, e.Z, e.GuildID = u.X, u.Y, u.Z, u.GuildID
			e.IsGM = u.Marker == 2
			e.PositionResetSerial++
			e.ClimbMode = 0
		}
		ev.Text = fmt.Sprintf("user %d enters", u.ID)
```

</details>

<details><summary>confirmedPlayerFeedback — internal/app/player_feedback.go:37</summary>

[Source branch](../../internal/app/player_feedback.go#L37)

```go
case proto.CharacterEnteredMap:
		if r, err := proto.DecodeUserEnter(p); err == nil && r.ID == a.state.SelfID && r.Marker != 0 {
			a.queuePlayerFeedback(r.ID, proto.PlayerSpawnFeedback)
		}
```

</details>

## Opcode 0202

**`0x0202` — UserLeave**

Removes a character from the receiving client's visible entities.

Declarations: [proto.UserLeave](../../internal/proto/opcodes.go#L229).

Source notes: Opcodes not named in Rapture's catalog. client handler 0x0059cf70 case 0x0202

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildUserLeave (server/internal/world/view.go)](../../server/internal/world/view.go#L235)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1311), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L40), [confirmedSummonRune (internal/app/summon_rune.go)](../../internal/app/summon_rune.go#L16), [confirmedVehicle (internal/app/vehicle.go)](../../internal/app/vehicle.go#L52), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L194)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildUserLeave — server/internal/world/view.go</summary>

[Source definition](../../server/internal/world/view.go#L235)

**Field operations in source order** — `w.U32(id)`.

```go
func buildUserLeave(id uint32) []byte {
	w := packet.New(0x0202)
	w.U32(id)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L206)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

<details><summary>DecodeSummonRune — internal/proto/summon_rune.go</summary>

[Source definition](../../internal/proto/summon_rune.go#L20)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U16()` → `r.U32()` → `r.U32()` → `r.U16()` → `r.U16()` → `r.Fixed(21)` → `r.Text()`.

```go
func DecodeSummonRune(p []byte) (v SummonRuneEvent, err error) {
	r := NewReader(p)
	v.Action = r.U8()
	switch v.Action {
	case SummonCast, SummonCastEnd:
		v.Caster, v.RemainingMS = r.U32(), r.U16()
	case SummonOffer:
		v.Offer, v.Caster, v.Map, v.RemainingMS = r.U32(), r.U32(), r.U16(), r.U16()
		v.Name = r.Fixed(21)
	case SummonResult:
		v.Message = r.Text()
	}
	return v, r.Err()
}
```

```go
type SummonRuneEvent struct {
	Action           uint8
	Caster, Offer    uint32
	Map, RemainingMS uint16
	Name, Message    string
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1311</summary>

[Source branch](../../internal/game/state.go#L1311)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:40</summary>

[Source branch](../../internal/game/state_entities_packets.go#L40)

```go
case proto.UserLeave, proto.MobLeave, proto.MapNpcLeave:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return ev.packetError(err)
		}
		delete(s.Entities, id)
		if ev.Op == proto.UserLeave {
			delete(s.ShopSigns, id)
			delete(s.PlayerForms, id)
			delete(s.Transforms, id)
		}
		if s.Target == id {
			s.Target = 0
		}
```

</details>

<details><summary>confirmedSummonRune — internal/app/summon_rune.go:16</summary>

[Source branch](../../internal/app/summon_rune.go#L16)

```go
if proto.Op(p) == proto.UserLeave {
		delete(a.summonRune.casts, proto.NewReader(p).U32())
		return
	}
```

</details>

<details><summary>confirmedVehicle — internal/app/vehicle.go:52</summary>

[Source branch](../../internal/app/vehicle.go#L52)

```go
if proto.Op(p) == proto.UserLeave {
		if len(p) >= 6 {
			delete(a.vehicle.states, proto.NewReader(p).U32())
		}
		return
	}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:194</summary>

[Source branch](../../internal/app/world_packets.go#L194)

```go
if ev.Op == proto.GXSummonRune || ev.Op == proto.UserLeave {
		a.confirmedSummonRune(p)
	}
```

</details>

## Opcode 0204

**`0x0204` — ItemBagToBag**

Requests an inventory move and reports the authoritative bag and slot changes.

Declarations: [packet.ItemBagToBag](../../server/internal/packet/packet.go#L86), [proto.ItemBagToBag](../../internal/proto/opcodes.go#L69).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L105)

**S→C serializers:** [buildBagToBag (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L88)

**Client receive paths:** [questMapInventoryChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L48), [Apply (internal/game/state.go)](../../internal/game/state.go#L1013), [applyInventoryPacket (internal/game/state_inventory_packets.go)](../../internal/game/state_inventory_packets.go#L31), [confirmedCompose (internal/app/compose.go)](../../internal/app/compose.go#L51), [confirmedEnchant (internal/app/enchant.go)](../../internal/app/enchant.go#L61), [confirmedGemLink (internal/app/gem_link.go)](../../internal/app/gem_link.go#L99), [confirmedGemRemove (internal/app/gem_remove.go)](../../internal/app/gem_remove.go#L81), [dispatchShortcut (internal/app/revolver.go)](../../internal/app/revolver.go#L482), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L89), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L93), [applyInventoryFeedback (internal/app/world_packets.go)](../../internal/app/world_packets.go#L322)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildBagToBag — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L88)

```go
func buildBagToBag(srcBag, srcSlot uint8, src *db.Item, destBag, destSlot uint8, dest *db.Item) []byte {
	w := packet.New(packet.ItemBagToBag)
	writeSlot(w, srcBag, srcSlot, src)
	writeSlot(w, destBag, destSlot, dest)
	return w.MustFinish()
}
```

</details>

<details><summary>ItemMovePacket — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L70)

**Field operations in source order** — `w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})`.

```go
func ItemMovePacket(srcBag, srcSlot, dstBag, dstSlot uint8) []byte {
	w := NewWriter(ItemBagToBag)
	w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})
	return w.Bytes()
}
```

</details>

<details><summary>DecodeWarehouseMove — internal/proto/warehouse.go</summary>

[Source definition](../../internal/proto/warehouse.go#L55)

**Field operations in source order** — `r.U32()`.

```go
func DecodeWarehouseMove(p []byte) (items [2]InventoryItem, money uint32, hasMoney bool, err error) {
	r := NewReader(p)
	items = [2]InventoryItem{readItemSlot(r), readItemSlot(r)}
	if err := r.Err(); err != nil {
		return items, 0, false, err
	}
	for _, item := range items {
		if item.Bag == GuildBankBag && int(item.Slot) >= GuildBankSlots {
			return items, 0, false, fmt.Errorf("guild bank: invalid slot %d", item.Slot)
		}
	}
	if (items[0].Bag == WarehouseBag && items[1].Bag != WarehouseBag) || (items[0].Bag == GuildBankBag && items[1].Bag != GuildBankBag) {
		money, hasMoney = r.U32(), true
	}
	return items, money, hasMoney, r.Err()
}
```

</details>

<details><summary>DecodeItemMove — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L47)

```go
func DecodeItemMove(p []byte) ([2]InventoryItem, error) {
	r := NewReader(p)
	m := [2]InventoryItem{readItemSlot(r), readItemSlot(r)}
	return m, r.Err()
}
```

```go
type InventoryItem struct {
	Bag, Slot, Type, TypeID uint8
	Quality                 uint16
	Gems                    [6]uint8
	Count                   uint16
	Craft                   string
}
```

</details>

<details><summary>handleItemBagToBag — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L762)

```go
func (s *Session) handleItemBagToBag(p []byte) {
	if len(p) < 6 || s.char == nil {
		return
	}
	srcBag, srcSlot, destBag, destSlot := p[2], p[3], p[4], p[5]
	if srcBag == WarehouseBag || destBag == WarehouseBag {
		s.handleWarehouseMove(srcBag, srcSlot, destBag, destSlot)
		return
	}
	if srcBag == guildBankBag || destBag == guildBankBag {
		s.handleGuildBankMove(srcBag, srcSlot, destBag, destSlot)
		return
	}
	// Anything entering an equipment slot must pass CUser::EnableEquipment;
	// a refused move echoes the unchanged slots.
	if rejected, reason := s.equipmentMoveFailure(srcBag, srcSlot, destBag, destSlot); reason != "" {
		s.log.Printf("GX Server World refused equip (%d,%d)->(%d,%d): %s", srcBag, srcSlot, destBag, destSlot, reason)
		s.send(buildBagToBag(srcBag, srcSlot, equippedOrCarried(s.items, srcBag, srcSlot),
			destBag, destSlot, equippedOrCarried(s.items, destBag, destSlot)), "0x0204 item move refused")
		s.send(buildEquipRefusal(rejected), "0x7F2B equipment refused")
		return
	}
	frame, ok := s.moveItem(srcBag, srcSlot, destBag, destSlot)
	if !ok {
		return
	}
	s.send(frame, "0x0204 item bag-to-bag")
	var slots []uint8
	if srcBag == 0 && srcSlot < 8 {
		slots = append(slots, srcSlot)
	}
	if destBag == 0 && destSlot < 8 && !(srcBag == 0 && srcSlot == destSlot) {
		slots = append(slots, destSlot)
	}
	if len(slots) > 0 {
		s.equipmentChanged(slots)
	}
	if srcBag == 0 || destBag == 0 {
		s.sendStatPackets()
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:105</summary>

[Source branch](../../server/internal/world/dispatch.go#L105)

```go
case packet.ItemBagToBag:
		s.handleItemBagToBag(p)
```

</details>

<details><summary>questMapInventoryChanged — internal/game/quest_map.go:48</summary>

[Source branch](../../internal/game/quest_map.go#L48)

```go
case proto.CharacterItems, proto.AddItem, proto.RemoveItem, proto.ItemBagToBag:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:1013</summary>

[Source branch](../../internal/game/state.go#L1013)

```go
case proto.MapAddItem, proto.MapRemoveItem, proto.CharacterItems, proto.ItemBagToBag, proto.WarehouseItemList, proto.AddItem, proto.RemoveItem, proto.SetMoney:
		return s.applyInventoryPacket(p, ev)
```

</details>

<details><summary>applyInventoryPacket — internal/game/state_inventory_packets.go:31</summary>

[Source branch](../../internal/game/state_inventory_packets.go#L31)

```go
case proto.ItemBagToBag:
		items, money, hasMoney, err := proto.DecodeWarehouseMove(p)
		if err != nil {
			return ev.packetError(err)
		}
		for _, it := range items {
			s.applyItem(it)
		}
		if hasMoney {
			s.Details.Money = money
		}
```

</details>

<details><summary>confirmedCompose — internal/app/compose.go:51</summary>

[Source branch](../../internal/app/compose.go#L51)

```go
case proto.ItemBagToBag:
		if v.refreshing && v.refresh.acknowledge(p) && len(v.refresh.pending) == 0 {
			v.pending, a.shop.pending = false, false
			a.syncBlacksmithItems()
			a.forgeResult(v.success)
			if !v.success {
				a.questMessageID(12037)
			}
		}
```

</details>

<details><summary>confirmedEnchant — internal/app/enchant.go:61</summary>

[Source branch](../../internal/app/enchant.go#L61)

```go
case proto.ItemBagToBag:
		if v.refreshing && v.refresh.acknowledge(p) && len(v.refresh.pending) == 0 {
			v.pending, a.shop.pending = false, false
			a.syncBlacksmithItems()
			a.forgeResult(v.success)
			if v.noGold {
				a.insufficientForgeGold(0, v.cost, 10102)
			} else {
				a.announceEnchant()
			}
		}
```

</details>

<details><summary>confirmedGemLink — internal/app/gem_link.go:99</summary>

[Source branch](../../internal/app/gem_link.go#L99)

```go
case proto.ItemBagToBag:
		if v.refreshing && v.refresh.acknowledge(p) && len(v.refresh.pending) == 0 {
			a.finishGemLink(v.success)
		}
```

</details>

<details><summary>confirmedGemRemove — internal/app/gem_remove.go:81</summary>

[Source branch](../../internal/app/gem_remove.go#L81)

```go
case proto.ItemBagToBag:
		if v.refreshing && v.refresh.acknowledge(p) && len(v.refresh.pending) == 0 {
			v.pending, a.shop.pending = false, false
			a.syncBlacksmithItems()
			a.forgeResult(v.success)
			if v.noGold && a.state.Inventory[v.hammer].Count == v.hammerCount {
				a.insufficientForgeGold(0, v.cost, 10013)
				return
			}
			id := 58
			if v.success {
				id = 57
			}
			a.systemMessage(3, id, map[string]string{"i": v.itemName})
		}
```

</details>

<details><summary>dispatchShortcut — internal/app/revolver.go:482</summary>

[Source branch](../../internal/app/revolver.go#L482)

```go
if proto.Op(p) == proto.UseItem || proto.Op(p) == proto.ItemBagToBag {
		a.inventory.pending = true
		a.inventory.deadline = a.clock + 10
	}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:89</summary>

[Source branch](../../internal/app/world_packets.go#L89)

```go
if proto.Op(p) == proto.ItemBagToBag && a.sound != nil && a.wv != nil {
		equipmentSoundType = a.equipmentMoveSoundType(p)
	}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:93</summary>

[Source branch](../../internal/app/world_packets.go#L93)

```go
if proto.Op(p) == proto.ItemBagToBag || proto.Op(p) == proto.ChangeAppearance || proto.Op(p) == proto.EnchantAdd || proto.Op(p) == proto.CloakAdd || proto.Op(p) == proto.CloakRemove {
		if slot, ok := a.selfSlot(); ok {
			previousAppearance = a.appearance(&slot)
		}
	}
```

</details>

<details><summary>applyInventoryFeedback — internal/app/world_packets.go:322</summary>

[Source branch](../../internal/app/world_packets.go#L322)

```go
if op == proto.ItemBagToBag {
		if a.bank.guildPending {
			items, err := proto.DecodeItemMove(p)
			if err == nil && [2]uint8{items[0].Bag, items[0].Slot} == a.bank.sourceMove && [2]uint8{items[1].Bag, items[1].Slot} == a.bank.destMove {
				a.inventory.pending = false
				a.bank.guildPending = false
			}
		} else {
			a.inventory.pending = false
		}
		if slot, ok := a.selfSlot(); ok && a.appearance(&slot) != previousAppearance && a.wv != nil {
			a.refreshSelf(a.wv)
		}
	}
```

</details>

## Opcode 0205

**`0x0205` — AddItem**

Requests pickup of a ground item. The world validates the pickup and sends an inventory slot update or a pickup error. A successful removal of the ground item is announced separately with [0x0402](protocol-targets.md#opcode-0402).

Declarations: [packet.AddItem](../../server/internal/packet/packet.go#L87), [proto.AddItem](../../internal/proto/opcodes.go#L70).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L103)

**S→C serializers:** [buildAddItem (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L95), [buildAddItemError (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L107)

**Client receive paths:** [questMapInventoryChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L48), [Apply (internal/game/state.go)](../../internal/game/state.go#L1013), [applyInventoryPacket (internal/game/state_inventory_packets.go)](../../internal/game/state_inventory_packets.go#L52), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L118), [confirmedQuest (internal/app/quests.go)](../../internal/app/quests.go#L136), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L181)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildAddItem — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L95)

```go
func buildAddItem(it *db.Item) []byte {
	w := packet.New(packet.AddItem)
	writeSlot(w, it.Bag, it.Slot, it)
	return w.MustFinish()
}
```

</details>

<details><summary>buildAddItemError — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L107)

**Field operations in source order** — `w.U8(0)` → `w.U8(code)`.

```go
func buildAddItemError(code uint8) []byte {
	w := packet.New(packet.AddItem)
	w.U8(0)
	w.U8(code)
	return w.MustFinish()
}
```

</details>

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L48)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeItemAdd — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L52)

```go
func DecodeItemAdd(p []byte) (InventoryItem, error) {
	r := NewReader(p)
	m := readItemSlot(r)
	return m, r.Err()
}
```

```go
type InventoryItem struct {
	Bag, Slot, Type, TypeID uint8
	Quality                 uint16
	Gems                    [6]uint8
	Count                   uint16
	Craft                   string
}
```

</details>

<details><summary>handlePickupItem — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L628)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handlePickupItem(p []byte) {
	if len(p) < 6 || s.char == nil {
		return
	}
	ch := s.char
	id, _ := packet.U32(p[2:])
	// CZone::GetPickItem: 3 missing, 0 reserved (CItem::PickEnable: the
	// owner, or its party for mob loot, for the first 30 s), 4 farther than
	// 10 units, 2 a quest item no active quest needs.
	mi, claim, ok := claimMapItem(ch.MapID, id)
	if !ok {
		s.send(buildAddItemError(3), "0x0205 pickup error")
		return
	}
	defer claim.Abort()
	if mi.OwnerID != 0 && mi.OwnerID != ch.ID && time.Since(mi.DroppedAt) < mapItemOwnerWindow &&
		(mi.NoParty || !samePartyIDs(mi.OwnerID, ch.ID)) {
		s.send(buildAddItemError(0), "0x0205 pickup reserved")
		return
	}
	if DistanceXZ(mi.PosX, mi.PosZ, ch.PosX, ch.PosZ) > 10 {
		s.send(buildAddItemError(4), "0x0205 pickup too far")
		return
	}
	if mi.Money == 0 && realType(mi.Item.Type) == 27 && !s.questNeeds(mi.Item.Type, mi.Item.TypeID) {
		s.send(buildAddItemError(2), "0x0205 pickup quest item not needed")
		return
	}
	if mi.Money > 0 {
		amount := mi.Money
		if mi.FromMob {
			amount = s.mobGoldBonus(amount)
		}
		after := *ch
		after.Money = uint32(min(uint64(ch.Money)+uint64(amount), db.MoneyCap))
		change := db.CharacterChange{Before: *ch, After: after, ItemsBefore: s.items, ItemsAfter: s.items}
		if err := db.CommitGameplay([]db.CharacterChange{change}, nil); err != nil {
			s.logErr("money pickup transaction", err)
			return
		}
		*ch = after
		claim.Finish(0)
		s.syncPlayer()

		gold := db.Item{Bag: 1, Type: moneyItemType, Quality: uint16(min(mi.Money, 65535)), Count: 1}
		s.log.Printf("GX Server World picked up money amount=%d new_money=%d", mi.Money, ch.Money)
		s.send(buildAddItem(&gold), "0x0205 pickup money")
		s.send(buildSetMoney(ch.Money), "0x0213 pickup money update")
		dispatchEntityLeave(ch.MapID, viewItem, mi.ID, "0x0402 pickup map remove item")
		return
	}
	adds, left, err := s.giveItem(&mi.Item, mi.Item.Count, maxStackOf(mi.Item.Type, mi.Item.TypeID))
	if err != nil {
		s.log.Printf("GX Server World pickup failed: %v", err)
		return
	}
	if len(adds) == 0 {
		s.send(buildAddItemError(1), "0x0205 pickup inventory full")
		return
	}
	for _, a := range adds {
		s.send(a, "0x0205 pickup add item")
	}
	updated := claim.Finish(left)
	dispatchEntityLeave(ch.MapID, viewItem, mi.ID, "0x0402 pickup map remove item")
	if left > 0 {
		dispatchItemEnter(ch.MapID, &updated, "0x0401 pickup map add remaining item")
	}

	s.log.Printf("GX Server World picked up map_item_id=%d type=%d/%d remaining=%d", mi.ID, mi.Item.Type, mi.Item.TypeID, left)
	s.questPickup(mi.Item.Type, mi.Item.TypeID)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:103</summary>

[Source branch](../../server/internal/world/dispatch.go#L103)

```go
case packet.AddItem:
		s.handlePickupItem(p)
```

</details>

<details><summary>questMapInventoryChanged — internal/game/quest_map.go:48</summary>

[Source branch](../../internal/game/quest_map.go#L48)

```go
case proto.CharacterItems, proto.AddItem, proto.RemoveItem, proto.ItemBagToBag:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:1013</summary>

[Source branch](../../internal/game/state.go#L1013)

```go
case proto.MapAddItem, proto.MapRemoveItem, proto.CharacterItems, proto.ItemBagToBag, proto.WarehouseItemList, proto.AddItem, proto.RemoveItem, proto.SetMoney:
		return s.applyInventoryPacket(p, ev)
```

</details>

<details><summary>applyInventoryPacket — internal/game/state_inventory_packets.go:52</summary>

[Source branch](../../internal/game/state_inventory_packets.go#L52)

```go
case proto.AddItem:
		if len(p) == 4 {
			ev.Text = fmt.Sprintf("item rejected: %d", p[3])
			break
		}
		it, err := proto.DecodeItemAdd(p)
		if err != nil {
			return ev.packetError(err)
		}
		// Rapture's gold acknowledgement uses a synthetic slot (26/0).
		// Only 0x0213 changes the balance; this packet must not replace a bag item.
		if it.Type != 26 || it.TypeID != 0 {
			s.applyItem(it)
		}
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:118</summary>

[Source branch](../../internal/app/audio.go#L118)

```go
case proto.AddItem:
		name := "ch_pikup001.ogg"
		if len(p) == 4 && p[2] == 0 {
			name = "ui_error001.ogg"
		}
		a.playSound(name, a.wv.pos[0], a.wv.pos[2])
```

</details>

<details><summary>confirmedQuest — internal/app/quests.go:136</summary>

[Source branch](../../internal/app/quests.go#L136)

```go
case proto.AddItem:
		if item, err := proto.DecodeItemAdd(p); err == nil && isQuestInventoryItem(item.Type) {
			a.offerItemQuest([2]uint8{item.Bag, item.Slot}, sdata.ItemKey{Type: item.Type, TypeID: item.TypeID}, 3, false)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:181</summary>

[Source branch](../../internal/app/system_chat.go#L181)

```go
case proto.AddItem:
		if len(p) == 4 {
			return
		}
		it, err := proto.DecodeItemAdd(p)
		if err == nil && it.Type != 26 {
			if name := itemName(it.Type, it.TypeID); name != "" {
				if a.msg.Get(52) != "" {
					a.state.AddChat(game.ChatLine{Text: a.msg.Format(52, map[string]string{"i": "\uFFFC " + name}), Style: 3, MessageID: 52, ItemType: it.Type, ItemID: it.TypeID})
				}
			}
		}
```

</details>

## Opcode 0206

**`0x0206` — RemoveItem**

Requests dropping an item from inventory. The server form reports the inventory removal, with separate layouts for removing the full slot and changing its quantity.

Declarations: [packet.RemoveItem](../../server/internal/packet/packet.go#L88), [proto.RemoveItem](../../internal/proto/opcodes.go#L71).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L101)

**S→C serializers:** [buildRemoveItem (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L127)

**Client receive paths:** [questMapInventoryChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L48), [Apply (internal/game/state.go)](../../internal/game/state.go#L1013), [applyInventoryPacket (internal/game/state_inventory_packets.go)](../../internal/game/state_inventory_packets.go#L66)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildRemoveItem — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L127)

**Field operations in source order** — `w.U8(it.Bag)` → `w.U8(it.Slot)` → `w.Bytes(make([]byte, 2))` → `w.Count(0)` → `w.Bytes([]byte{it.Type, it.TypeID})` → `w.Count(it.Count)`.

```go
func buildRemoveItem(it *db.Item, full bool) []byte {
	w := packet.New(packet.RemoveItem)
	w.U8(it.Bag)
	w.U8(it.Slot)
	if full {
		w.Bytes(make([]byte, 2))
		w.Count(0)
	} else {
		w.Bytes([]byte{it.Type, it.TypeID})
		w.Count(it.Count)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>ItemDropPacket — internal/proto/shop.go</summary>

[Source definition](../../internal/proto/shop.go#L35)

**Field operations in source order** — `w.Raw([]byte{bag, slot})` → `w.Count(count)`.

```go
func ItemDropPacket(bag, slot uint8, count uint16) []byte {
	w := NewWriter(RemoveItem)
	w.Raw([]byte{bag, slot})
	w.Count(count)
	return w.Bytes()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

<details><summary>handleDropItem — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L547)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.Count()`.

```go
func (s *Session) handleDropItem(p []byte) {
	if len(p) < 5 || s.char == nil {
		return
	}
	ch := s.char
	r := packet.NewReader(p)
	bag, slot, req := r.U8(), r.U8(), r.Count()
	if r.Err() != nil {
		return
	}
	// Equipped items (bag 0) must be unequipped before they can be dropped.
	if bag == 0 || !isValidItemPosition(bag, slot) {
		return
	}
	i := findItem(s.items, bag, slot)
	if i < 0 {
		return
	}
	it := s.items[i]
	n := req
	if n == 0 || n > it.Count {
		n = it.Count
	}
	if n == 0 {
		return
	}
	dropped := it
	dropped.Count, dropped.Bag, dropped.Slot, dropped.UID = n, 0, 0, 0
	// CUser::ItemDrop: the dropper owns it (no party share), at
	// CUser::GetDropPosRand: within half a unit, at the character's height.
	x, z := dropPosition(ch.PosX, ch.PosZ)
	mi := MapItem{ID: nextMapItemID(), Item: dropped, OwnerID: ch.ID, NoParty: true, DroppedAt: time.Now(), PosX: x, PosY: ch.PosY, PosZ: z}
	res := it
	res.Count = it.Count - n
	after := append([]db.Item(nil), s.items...)
	if res.Count == 0 {
		after = append(after[:i], after[i+1:]...)
	} else {
		after[i] = res
	}
	if err := db.CommitItems(ch.ID, s.items, after); err != nil {
		s.logErr("drop transaction", err)
		return
	}
	s.items = after

	addMapItem(ch.MapID, mi)
	s.log.Printf("GX Server World dropped item uid=%d map_item_id=%d type=%d/%d count=%d remaining=%d", it.UID, mi.ID, it.Type, it.TypeID, n, res.Count)
	s.send(buildRemoveItem(&res, res.Count == 0), "0x0206 drop remove item")
	dispatchItemEnter(ch.MapID, &mi, "0x0401 drop map add item")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:101</summary>

[Source branch](../../server/internal/world/dispatch.go#L101)

```go
case packet.RemoveItem:
		s.handleDropItem(p)
```

</details>

<details><summary>questMapInventoryChanged — internal/game/quest_map.go:48</summary>

[Source branch](../../internal/game/quest_map.go#L48)

```go
case proto.CharacterItems, proto.AddItem, proto.RemoveItem, proto.ItemBagToBag:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:1013</summary>

[Source branch](../../internal/game/state.go#L1013)

```go
case proto.MapAddItem, proto.MapRemoveItem, proto.CharacterItems, proto.ItemBagToBag, proto.WarehouseItemList, proto.AddItem, proto.RemoveItem, proto.SetMoney:
		return s.applyInventoryPacket(p, ev)
```

</details>

<details><summary>applyInventoryPacket — internal/game/state_inventory_packets.go:66</summary>

[Source branch](../../internal/game/state_inventory_packets.go#L66)

```go
case proto.RemoveItem:
		r := proto.NewReader(p)
		bag, slot, typ, id, count := r.U8(), r.U8(), r.U8(), r.U8(), r.Count()
		if err := r.Err(); err != nil {
			return ev.packetError(err)
		}
		key := [2]uint8{bag, slot}
		it := s.Inventory[key]
		it.Bag, it.Slot, it.Type, it.TypeID, it.Count = bag, slot, typ, id, count
		s.applyItem(it)
```

</details>

## Opcode 0207

**`0x0207` — ExpGain**

Applies experience gains to the character's client-side progression display.

Declarations: [packet.ExpGain](../../server/internal/packet/packet.go#L41), [proto.ExpGain](../../internal/proto/opcodes.go#L25).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildExpGain (server/internal/world/combat.go)](../../server/internal/world/combat.go#L633)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L974), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L158)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildExpGain — server/internal/world/combat.go</summary>

[Source definition](../../server/internal/world/combat.go#L633)

**Field operations in source order** — `w.U32(credited.base)` → `w.U32(credited.perfect)`.

```go
func buildExpGain(credited experienceCredit) []byte {
	w := packet.New(packet.ExpGain)
	w.U32(credited.base)
	w.U32(credited.perfect)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeExperienceGain — internal/proto/experience.go</summary>

[Source definition](../../internal/proto/experience.go#L7)

**Field operations in source order** — `r.U32()` → `r.U32()`.

```go
func DecodeExperienceGain(p []byte) (ExperienceGain, error) {
	r := NewReader(p)
	gain := ExperienceGain{Base: r.U32(), Perfect: r.U32()}
	return gain, r.Err()
}
```

```go
type ExperienceGain struct{ Base, Perfect uint32 }
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:974</summary>

[Source branch](../../internal/game/state.go#L974)

```go
case proto.ExpGain:
		gain, err := proto.DecodeExperienceGain(p)
		if err != nil {
			return fail(err)
		}
		s.Details.Exp = uint32(min(uint64(s.Details.Exp)+uint64(gain.Base)+uint64(gain.Perfect), uint64(^uint32(0))))
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:158</summary>

[Source branch](../../internal/app/system_chat.go#L158)

```go
case proto.ExpGain:
		gain, err := proto.DecodeExperienceGain(p)
		if err != nil {
			return
		}
		if gain.Base != 0 {
			a.systemMessage(3, 50, map[string]string{"b": number(gain.Base)})
		}
		if gain.Perfect != 0 {
			a.systemMessage(3, 66, map[string]string{"b": number(gain.Perfect)})
		}
```

</details>

## Opcode 0208

**`0x0208` — SetStatPoint**

Requests spending a stat point and returns the resulting stat allocation information.

Declarations: [packet.SetStatPoint](../../server/internal/packet/packet.go#L89), [proto.SetStatPoint](../../internal/proto/opcodes.go#L72).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L227)

**S→C serializers:** [handleSetStatPoint (server/internal/world/skills.go)](../../server/internal/world/skills.go#L265)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L689), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L210)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleSetStatPoint — server/internal/world/skills.go</summary>

[Source definition](../../server/internal/world/skills.go#L265)

**Field operations in source order** — `packet.U16(p[2+2*i:])` → `w.U16(v)`.

```go
func (s *Session) handleSetStatPoint(p []byte) {
	if len(p) < 14 || s.char == nil {
		return
	}
	ch := s.char
	var d [6]uint16
	total := uint32(0)
	for i := range d {
		d[i], _ = packet.U16(p[2+2*i:])
		total += uint32(d[i])
	}
	if total == 0 || total > uint32(ch.StatPoint) {
		s.log.Printf("GX Server World rejected stat points total=%d available=%d", total, ch.StatPoint)
		return
	}
	// A stat set to the DB cap by a GM must remain persistible after a
	// normal allocation too. Refuse the whole request before spending points.
	for i, base := range []uint16{ch.Str, ch.Dex, ch.Rec, ch.Int, ch.Wis, ch.Luc} {
		if d[i] > 0 && uint32(base)+uint32(d[i]) > db.BaseStatCap {
			s.log.Printf("GX Server World rejected stat allocation beyond base-stat limit")
			return
		}
	}
	add := func(v *uint16, n uint16) { *v += n }
	add(&ch.Str, d[0])
	add(&ch.Dex, d[1])
	add(&ch.Rec, d[2])
	add(&ch.Int, d[3])
	add(&ch.Wis, d[4])
	add(&ch.Luc, d[5])
	ch.StatPoint -= uint16(total)
	s.persist()
	stats := s.stats()
	w := packet.New(packet.SetStatPoint)
	for _, v := range d {
		w.U16(v)
	}
	s.send(w.MustFinish(), "0x0208 stat point applied")
	s.send(buildAdditionalStats(&stats), "0x0526 additional stats after stat allocation")
	if d[2] > 0 {
		s.send(buildMaxEnergy(ch, 0, stats.MaxHP), "0x050B max hp")
	}
	if d[1] > 0 {
		s.send(buildMaxEnergy(ch, 1, stats.MaxSP), "0x050B max sp")
	}
	if d[4] > 0 {
		s.send(buildMaxEnergy(ch, 2, stats.MaxMP), "0x050B max mp")
	}
	s.log.Printf("GX Server World applied stat points character_id=%d deltas=%v remaining=%d", ch.ID, d, ch.StatPoint)
}
```

</details>

<details><summary>StatPointsPacket — internal/proto/stats.go</summary>

[Source definition](../../internal/proto/stats.go#L15)

**Field operations in source order** — `w.U16(n)`.

```go
func StatPointsPacket(d StatPoints) []byte {
	w := NewWriter(SetStatPoint)
	for _, n := range d {
		w.U16(n)
	}
	return w.Bytes()
}
```

```go
type StatPoints [6]uint16
```

</details>

<details><summary>DecodeStatPoints — internal/proto/stats.go</summary>

[Source definition](../../internal/proto/stats.go#L23)

**Field operations in source order** — `r.U16()`.

```go
func DecodeStatPoints(p []byte) (d StatPoints, err error) {
	r := NewReader(p)
	for i := range d {
		d[i] = r.U16()
	}
	return d, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:227</summary>

[Source branch](../../server/internal/world/dispatch.go#L227)

```go
case packet.SetStatPoint:
		s.handleSetStatPoint(p)
```

</details>

<details><summary>Apply — internal/game/state.go:689</summary>

[Source branch](../../internal/game/state.go#L689)

```go
case proto.SetStatPoint:
		d, err := proto.DecodeStatPoints(p)
		if err != nil {
			return fail(err)
		}
		s.applyStatPoints(d)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:210</summary>

[Source branch](../../internal/app/world_packets.go#L210)

```go
if ev.Op == proto.SetStatPoint || ev.Op == proto.StatsReset {
		a.status.pending = false
		if a.statusUI != nil {
			a.statusUI.Clear()
		}
	}
```

</details>

## Opcode 0209

**`0x0209` — LearnNewSkill**

Requests learning a skill and reports the result to the client skill book.

Declarations: [packet.LearnNewSkill](../../server/internal/packet/packet.go#L91), [proto.LearnNewSkill](../../internal/proto/opcodes.go#L74).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L225)

**S→C serializers:** [buildLearnSkillError (server/internal/world/skills.go)](../../server/internal/world/skills.go#L130), [buildLearnSkillResult (server/internal/world/skills.go)](../../server/internal/world/skills.go#L159)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L786), [confirmedPlayerFeedback (internal/app/player_feedback.go)](../../internal/app/player_feedback.go#L48), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L205), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L216)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildLearnSkillError — server/internal/world/skills.go</summary>

[Source definition](../../server/internal/world/skills.go#L130)

**Field operations in source order** — `w.U8(reason)` → `w.U8(0)` → `w.U16(skillID)` → `w.U8(level)`.

```go
func buildLearnSkillError(reason uint8, skillID uint16, level uint8) []byte {
	w := packet.New(packet.LearnNewSkill)
	w.U8(reason)
	w.U8(0)
	w.U16(skillID)
	w.U8(level)
	return w.MustFinish()
}
```

</details>

<details><summary>buildLearnSkillResult — server/internal/world/skills.go</summary>

[Source definition](../../server/internal/world/skills.go#L159)

**Field operations in source order** — `w.U8(resultByte(ok))` → `w.U8(number)` → `w.U16(skillID)` → `w.U8(level)`.

```go
func buildLearnSkillResult(ok bool, number uint8, skillID uint16, level uint8) []byte {
	w := packet.New(packet.LearnNewSkill)
	w.U8(resultByte(ok))
	w.U8(number)
	w.U16(skillID)
	w.U8(level)
	return w.MustFinish()
}
```

</details>

<details><summary>LearnSkillPacket — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L81)

**Field operations in source order** — `w.U16(id)` → `w.U8(level)`.

```go
func LearnSkillPacket(id uint16, level uint8) []byte {
	w := NewWriter(LearnNewSkill)
	w.U16(id)
	w.U8(level)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeLearnResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L74)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U16()` → `r.U8()`.

```go
func DecodeLearnResult(p []byte) (m LearnResult, err error) {
	r := NewReader(p)
	m.Result, m.Number, m.ID, m.Level = r.U8(), r.U8(), r.U16(), r.U8()
	return m, r.Err()
}
```

```go
type LearnResult struct {
	Result, Number uint8
	ID             uint16
	Level          uint8
}
```

</details>

<details><summary>handleLearnSkill — server/internal/world/skills.go</summary>

[Source definition](../../server/internal/world/skills.go#L169)

**Field operations in source order** — `packet.U16(p[2:])`.

```go
func (s *Session) handleLearnSkill(p []byte) {
	if len(p) < 5 || s.char == nil {
		return
	}
	ch := s.char
	skillID, _ := packet.U16(p[2:])
	level := p[4]
	// CUser::LearnSkill / EnableLearnSkill (0x004842e0 / 0x00484080):
	// levels 1-3; a new skill starts at level 1 and a known one goes to
	// any higher level; then skill points (error 1), level (2), and the
	// country, job and TypeShow (3). No prerequisite skill.
	reject := func(code uint8, why string) {
		s.log.Printf("GX Server World rejected learn skill skill_id=%d level=%d: %s", skillID, level, why)
		s.send(buildLearnSkillError(code, skillID, level), "0x0209 learn skill rejected")
	}
	def := db.MustDefs().Skill(skillID, level)
	if level < 1 || level > 3 || def == nil {
		reject(3, "no such skill/level")
		return
	}
	existing := -1
	for i, k := range s.skills {
		if k.SkillID == skillID {
			existing = i
		}
	}
	if existing >= 0 {
		if s.skills[existing].Level >= level {
			reject(3, "level already known")
			return
		}
	} else if level != 1 {
		return
	}
	cost := uint16(def.SkillPointCost)
	switch {
	case ch.SkillPoint < cost:
		reject(1, "not enough skill points")
		return
	case ch.Level < def.ReqLevel:
		reject(2, "level too low")
		return
	case !skillCountryAllows(def.Country, ch.Race):
		s.log.Printf("GX Server World rejected learn skill skill_id=%d: country %d", skillID, def.Country)
		return
	case int(ch.Class) >= len(def.ClassEligible) || !def.ClassEligible[ch.Class] || def.TypeShow == 0:
		reject(3, "job or hidden skill")
		return
	}
	var learned db.CharacterSkill
	var previous *db.CharacterSkill
	if existing >= 0 {
		copy := s.skills[existing]
		previous = &copy
		learned = copy
		learned.Level, learned.Delay = level, 0
	} else {
		var number uint8
		for _, k := range s.skills {
			number = max(number, k.Number)
		}
		if number == 255 {
			reject(3, "skill slots exhausted")
			return
		}
		learned = db.CharacterSkill{SkillID: skillID, Level: level, Number: number + 1}
	}
	learned.Delay = s.remainingSkillDelay(skillID)
	after := *ch
	after.SkillPoint -= cost
	if err := db.CommitLearnSkill(*ch, after, previous, learned); err != nil {
		s.logErr("learned skill transaction", err)
		reject(3, "database error")
		return
	}
	ch.SkillPoint = after.SkillPoint
	if existing >= 0 {
		s.skills[existing] = learned
	} else {
		s.skills = append(s.skills, learned)
		sort.Slice(s.skills, func(i, j int) bool { return s.skills[i].Number < s.skills[j].Number })
	}
	s.syncPlayer()

	s.log.Printf("GX Server World learned skill number=%d skill_id=%d level=%d remaining_skill_point=%d", learned.Number, skillID, level, ch.SkillPoint)
	s.send(buildLearnSkillResult(true, learned.Number, skillID, level), "0x0209 learn skill ok")
	s.sendPlayerFeedback(proto.PlayerSkillFeedback)
	if learned.Delay > 0 {
		s.sendSkillCooldown(skillID, uint16(learned.Delay), skilltiming.ReuseSeconds(def.ResetTimeSeconds))
	}
	// Passive bonuses (weapon/shield masteries, ability passives) change the
	// final attack, defense and pools the moment the level is learned.
	s.sendStatPackets()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:225</summary>

[Source branch](../../server/internal/world/dispatch.go#L225)

```go
case packet.LearnNewSkill:
		s.handleLearnSkill(p)
```

</details>

<details><summary>Apply — internal/game/state.go:786</summary>

[Source branch](../../internal/game/state.go#L786)

```go
case proto.LearnNewSkill:
		result, err := proto.DecodeLearnResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastLearn = result
		if result.Result == 0 {
			s.Skills[result.Number] = proto.LearnedSkill{ID: result.ID, Level: result.Level, Number: result.Number}
		}
```

</details>

<details><summary>confirmedPlayerFeedback — internal/app/player_feedback.go:48</summary>

[Source branch](../../internal/app/player_feedback.go#L48)

```go
case proto.LearnNewSkill:
		if a.state.LastLearn.Result == 0 {
			a.queuePlayerFeedback(a.state.SelfID, proto.PlayerSkillFeedback)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:205</summary>

[Source branch](../../internal/app/system_chat.go#L205)

```go
case proto.LearnNewSkill:
		if r := s.LastLearn; r.Result == 0 {
			if name := skillName(r.ID, r.Level); name != "" {
				a.systemMessage(3, 59, map[string]string{"s": name})
			}
		}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:216</summary>

[Source branch](../../internal/app/world_packets.go#L216)

```go
if ev.Op == proto.LearnNewSkill {
		a.skills.pending = false
		result := a.state.LastLearn
		if result.Result == 0 {
			a.loadSkills()
			cost := uint16(a.skillDefs[sdata.SkillKey{ID: result.ID, Level: result.Level}].Points)
			a.state.Details.SkillPoint -= min(a.state.Details.SkillPoint, cost)
		}
	}
```

</details>

## Opcode 020a

**`0x020A` — CharacterEnteredPortal**

Reports entry into a map portal. GX validates the portal and uses the configured destination when allowed.

Declarations: [packet.CharacterEnteredPortal](../../server/internal/packet/packet.go#L92), [proto.CharacterEnteredPortal](../../internal/proto/opcodes.go#L75).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L219)

**S→C serializers:** [buildPortalResult (server/internal/world/partyzone.go)](../../server/internal/world/partyzone.go#L95)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L58)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildPortalResult — server/internal/world/partyzone.go</summary>

[Source definition](../../server/internal/world/partyzone.go#L95)

**Field operations in source order** — `w.U8(index)` → `w.U8(result)`.

```go
func buildPortalResult(index, result uint8) []byte {
	w := packet.New(packet.CharacterEnteredPortal)
	w.U8(index)
	w.U8(result)
	return w.MustFinish()
}
```

</details>

<details><summary>PortalRequestPacket — internal/proto/portal.go</summary>

[Source definition](../../internal/proto/portal.go#L12)

**Field operations in source order** — `w.U8(index)`.

```go
func PortalRequestPacket(index uint8) []byte {
	w := NewWriter(CharacterEnteredPortal)
	w.U8(index)
	return w.Bytes()
}
```

</details>

<details><summary>DecodePortalResult — internal/proto/portal.go</summary>

[Source definition](../../internal/proto/portal.go#L18)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodePortalResult(p []byte) (PortalResult, error) {
	r := NewReader(p)
	v := PortalResult{Index: r.U8(), Code: r.U8()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if r.Remaining() != 0 {
		return v, fmt.Errorf("invalid portal result length")
	}
	return v, nil
}
```

```go
type PortalResult struct{ Index, Code uint8 }
```

</details>

<details><summary>PortalMessageID — internal/proto/portal.go</summary>

[Source definition](../../internal/proto/portal.go#L32)

```go
func PortalMessageID(code uint8) int {
	ids := [...]int{8038, 8039, 8040, 8041, 8042, 0, 8044, 8047, 8045, 6600, 6601, 6602, 6603}
	if int(code) < len(ids) {
		return ids[code]
	}
	return 0
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:219</summary>

[Source branch](../../server/internal/world/dispatch.go#L219)

```go
case packet.CharacterEnteredPortal:
		if len(p) >= 3 {
			s.handleEnteredPortal(p[2])
		}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:58</summary>

[Source branch](../../internal/app/world_packets.go#L58)

```go
if proto.Op(p) == proto.CharacterEnteredPortal {
		a.confirmedPortalResult(p)
		return
	}
```

</details>

## Opcode 020b

**`0x020B` — CharacterMapTeleport**

Sends the destination map and position for a world transfer.

Declarations: [packet.CharacterMapTeleport](../../server/internal/packet/packet.go#L93), [proto.CharacterMapTeleport](../../internal/proto/opcodes.go#L76).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterMapPosition (server/internal/world/character.go)](../../server/internal/world/character.go#L507)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L1219), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L292)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterMapPosition — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L507)

**Field operations in source order** — `w.U32(charID(ch))` → `w.U16(realMap(mapID))` → `w.F32(x)` → `w.F32(y)` → `w.F32(z)`.

```go
func buildCharacterMapPosition(ch *db.Character) []byte {
	mapID := uint16(0)
	if ch != nil {
		mapID = ch.MapID
	}
	x, y, z := charPos(ch)
	w := packet.New(packet.CharacterMapTeleport)
	w.U32(charID(ch))
	w.U16(realMap(mapID))
	w.F32(x)
	w.F32(y)
	w.F32(z)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeMapPosition — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L410)

**Field operations in source order** — `r.U32()` → `r.U16()` → `r.F32()` → `r.F32()` → `r.F32()`.

```go
func DecodeMapPosition(p []byte) (m MapPosition, err error) {
	r := NewReader(p)
	m.ID, m.MapID, m.X, m.Y, m.Z = r.U32(), r.U16(), r.F32(), r.F32(), r.F32()
	return m, r.Err()
}
```

```go
type MapPosition struct {
	ID      uint32
	MapID   uint16
	X, Y, Z float32
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

### Dispatch and client processing

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:1219</summary>

[Source branch](../../internal/game/state.go#L1219)

```go
case proto.CharacterMapTeleport:
		m, err := proto.DecodeMapPosition(p)
		if err != nil {
			return fail(err)
		}
		if m.ID == s.SelfID {
			if s.MapID != m.MapID {
				ev.MapLoadAck = s.Phase == PhaseInWorld
				s.Weather = proto.Weather{}
				s.Relics = nil // a map without relics sends no 0x2101
				s.MapQuestNPCs, s.MapQuestNPCsReady = nil, false
				s.questNPCStaging, s.questNPCStagingActive = nil, false
				s.resetQuestMobs()
				s.Guild.RankingPointsKnown = false
				s.GroundItems = map[uint32]proto.GroundItem{}
				s.Entities = map[uint32]*Entity{}
				for id := range s.PlayerForms {
					if id != s.SelfID {
						delete(s.PlayerForms, id)
					}
				}
				for id := range s.Transforms {
					if id != s.SelfID {
						delete(s.Transforms, id)
					}
				}
				s.MyShop, s.ShopView, s.ShopSigns = MyShopState{}, ShopViewState{}, nil
				s.Self.ShopTitle = ""
				s.Target = 0
			}
			s.Self.Sitting = false
			s.MapID, s.Self.X, s.Self.Y, s.Self.Z = m.MapID, m.X, m.Y, m.Z
		}
		ev.Text = fmt.Sprintf("map %d pos=(%.1f,%.1f,%.1f)", m.MapID, m.X, m.Y, m.Z)
```

</details>

<details><summary>confirmedPosition — internal/app/world_motion.go:292</summary>

[Source branch](../../internal/app/world_motion.go#L292)

```go
case proto.CharacterMove, proto.CharacterMapTeleport, proto.CharacterResurrect:
		if proto.NewReader(p).U32() != a.state.SelfID {
			return
		}
		if proto.Op(p) != proto.CharacterMove {
			v.sitPending, v.sitAttack = false, 0
			if v.self != nil && (v.self.PlayingAction(10) || v.self.PlayingAction(11)) {
				v.self.ReleaseAction()
			}
			delete(v.dashes, a.state.SelfID)
			v.ladder.Active = false
			v.ladderFinishing = false
			v.ladderRetryAt = a.clock + .35
		}
		v.slope.Frames = 0
		v.clearVisualCorrection()
		pos := render.V3{a.state.Self.X, a.state.Self.Y, a.state.Self.Z}
		if proto.Op(p) != proto.CharacterMove && v.world != nil {
			pos = v.world.EntryPosition(pos)
			a.state.Self.X, a.state.Self.Y, a.state.Self.Z = pos[0], pos[1], pos[2]
		}
		v.place(pos)
		if proto.Op(p) != proto.CharacterMove {
			// A relocation can land on very different ground: rebuild the
			// orbit behind the character instead of carrying the old offset.
			v.resetCamera()
			v.rotateEye(0, 0) // keep the eye above the new terrain
		}
		v.combatHeading = render.V3{}
		v.approachTarget = 0
		v.snapRenderedCamera()
		v.moving, v.turning, v.motion, v.sendT = false, false, 0, 0
		v.waterDirty = false
		v.waterFallSpeed = 0
		v.jumping, v.jumpPending = false, false
		v.jumpActive, v.jumpMoved, v.landingAction = false, false, landingAction{}
		v.groundFall = 0
		v.evading = false
		v.travel = false
		if v.self != nil && v.self.PlayingAction(8) {
			v.self.ReleaseAction()
		}
		if proto.Op(p) != proto.CharacterMove {
			v.autoRun = false
		}
		if proto.Op(p) == proto.CharacterMove {
			v.motion = a.state.Self.Motion
			v.moving = v.motion&0x3f != 0
			angle := float64(a.state.Self.Dir) / 65536 * 2 * math.Pi
			v.facing = render.V3{float32(math.Sin(angle)), 0, float32(math.Cos(angle))}
		}
```

</details>

## Opcode 020c

**`0x020C` — Gatekeeper**

Requests a gatekeeper route and reports the outcome of the NPC travel request.

Declarations: [packet.Gatekeeper](../../server/internal/packet/packet.go#L77), [proto.Gatekeeper](../../internal/proto/opcodes.go#L61).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L179)

**S→C serializers:** [buildGatekeeperResult (server/internal/world/npcquest.go)](../../server/internal/world/npcquest.go#L226)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L512)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildGatekeeperResult — server/internal/world/npcquest.go</summary>

[Source definition](../../server/internal/world/npcquest.go#L226)

**Field operations in source order** — `w.Bool(ok)` → `w.U32(money)`.

```go
func buildGatekeeperResult(ok bool, money uint32) []byte {
	w := packet.New(packet.Gatekeeper)
	w.Bool(ok)
	w.U32(money)
	return w.MustFinish()
}
```

</details>

<details><summary>GatekeeperPacket — internal/proto/gatekeeper.go</summary>

[Source definition](../../internal/proto/gatekeeper.go#L21)

**Field operations in source order** — `w.U32(id)` → `w.U8(destination)`.

```go
func GatekeeperPacket(id uint32, destination uint8) []byte {
	w := NewWriter(Gatekeeper)
	w.U32(id)
	w.U8(destination)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeGatekeeperResult — internal/proto/gatekeeper.go</summary>

[Source definition](../../internal/proto/gatekeeper.go#L10)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeGatekeeperResult(p []byte) (GatekeeperResult, error) {
	r := NewReader(p)
	v := GatekeeperResult{Result: r.U8(), Money: r.U32()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Result > 1 {
		return v, fmt.Errorf("invalid gatekeeper result")
	}
	return v, nil
}
```

```go
type GatekeeperResult struct {
	Result uint8
	Money  uint32
}
```

</details>

<details><summary>handleGatekeeper — server/internal/world/npcquest.go</summary>

[Source definition](../../server/internal/world/npcquest.go#L236)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handleGatekeeper(p []byte) {
	if len(p) < 7 || s.char == nil {
		return
	}
	ch := s.char
	npcID, _ := packet.U32(p[2:])
	gate := p[6]
	fail := func(why string) {
		s.log.Printf("GX Server World gatekeeper refused: %s", why)
		s.send(buildGatekeeperResult(false, ch.Money), "0x020C gatekeeper (refused)")
	}
	npc, ok := npcOnMap(ch.MapID, npcID)
	if gate > 2 || !ok || npc.Type != npcTypeGatekeeper || DistanceXZ(npc.PosX, npc.PosZ, ch.PosX, ch.PosZ) >= gatekeeperReach {
		fail("no gatekeeper in reach")
		return
	}
	def := findNpcDef(npc.Type, npc.TypeID)
	if def == nil || (def.Country != 2 && def.Country != s.faction) {
		fail("wrong faction")
		return
	}
	g := def.Gates[gate]
	if g.empty() {
		fail("empty destination")
		return
	}
	if !s.canEnterMap(g.MapID, ch.Level) || !hasGrid(g.MapID) {
		fail("no gold or unknown map")
		return
	}
	fee := g.Money
	if s.inGuildHouseZone() {
		guildMu.Lock()
		guildOf := s.player.guild.guild
		if guildOf == nil {
			guildMu.Unlock()
			s.houseNpcRefusal(guildBankRefused, guildBankRanked)
			return
		}
		rate := guildOf.gateRate()
		guildMu.Unlock()
		fee = houseRound(float64(fee) * rate)
	}
	if ch.Money < fee {
		fail("no gold")
		return
	}
	ch.Money -= fee
	s.persist()
	s.send(buildGatekeeperResult(true, ch.Money), "0x020C gatekeeper")
	s.log.Printf("GX Server World gatekeeper to map %d for %d", g.MapID, g.Money)
	s.applyTeleport(g.MapID, g.X, g.Y+.9, g.Z, "gatekeeper")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:179</summary>

[Source branch](../../server/internal/world/dispatch.go#L179)

```go
case packet.Gatekeeper:
		s.handleGatekeeper(p)
```

</details>

<details><summary>Apply — internal/game/state.go:512</summary>

[Source branch](../../internal/game/state.go#L512)

```go
case proto.Gatekeeper:
		result, err := proto.DecodeGatekeeperResult(p)
		if err != nil {
			return fail(err)
		}
		s.Details.Money = result.Money
		s.LastGatekeeper = result
		s.GatekeeperSerial++
```

</details>

## Opcode 020e

**`0x020E` — UserKillCountUpdate**

Refreshes the character's PvP kill count state.

Declarations: [packet.UserKillCountUpdate](../../server/internal/packet/packet.go#L94), [proto.UserKillCountUpdate](../../internal/proto/opcodes.go#L77).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildKillCountUpdate (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L75)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L363)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildKillCountUpdate — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L75)

**Field operations in source order** — `w.U8(index)` → `w.U32(value)`.

```go
func buildKillCountUpdate(index uint8, value uint32) []byte {
	w := packet.New(packet.UserKillCountUpdate)
	w.U8(index)
	w.U32(value)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodePvPCountUpdate — internal/proto/pvp_count.go</summary>

[Source definition](../../internal/proto/pvp_count.go#L12)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodePvPCountUpdate(p []byte) (PvPCountUpdate, error) {
	r := NewReader(p)
	v := PvPCountUpdate{Index: r.U8(), Value: r.U32()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if r.Remaining() != 0 {
		return v, fmt.Errorf("pvp count: %d trailing bytes", r.Remaining())
	}
	return v, nil
}
```

```go
type PvPCountUpdate struct {
	Index uint8
	Value uint32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:363</summary>

[Source branch](../../internal/game/state.go#L363)

```go
case proto.UserKillCountUpdate:
		value, err := proto.DecodePvPCountUpdate(p)
		if err != nil {
			return fail(err)
		}
		if value.Index < uint8(len(s.PvPCountsKnown)) {
			s.PvPCountsKnown[value.Index] = true
		}
		switch value.Index {
		case 0:
			s.Details.Kills = value.Value
			s.Self.PvPKills, s.Self.PvPKillsKnown = value.Value, true
			if s.Self.Shape != nil {
				s.Self.Shape.Kills = value.Value
			}
		case 1:
			s.Details.Deaths = value.Value
		case 2:
			s.Details.Wins = value.Value
		case 3:
			s.Details.Losses = value.Value
		}
```

</details>

## Opcode 020f

**`0x020F` — CountryKillCount**

Sends faction kill count state used by the goddess blessing display.

Declarations: [proto.CountryKillCount](../../internal/proto/opcodes.go#L78).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [kcBroadcast (server/internal/world/killcount.go)](../../server/internal/world/killcount.go#L241)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L332)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>kcBroadcast — server/internal/world/killcount.go</summary>

[Source definition](../../server/internal/world/killcount.go#L241)

**Field operations in source order** — `w.U8(uint8(c))` → `w.U32(count)`.

```go
func kcBroadcast(c int, snapshot bool) {
	kcSendMu.Lock()
	defer kcSendMu.Unlock()
	kcMu.Lock()
	count := min(kcWorld[c].count, kcMaxKill())
	var details []byte
	if snapshot {
		details = blessingSnapshotLocked(uint8(c), false)
	}
	kcMu.Unlock()
	w := packet.New(0x020F)
	w.U8(uint8(c))
	w.U32(count)
	frame := w.MustFinish()
	for _, p := range AllPlayers() {
		if int(p.Faction()) == c {
			p.Send(frame, "0x020F country kill count")
			if details != nil {
				p.Send(details, "GX blessing snapshot")
			}
		}
	}
}
```

</details>

<details><summary>DecodeBlessing — internal/proto/blessing.go</summary>

[Source definition](../../internal/proto/blessing.go#L12)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()`.

```go
func DecodeBlessing(p []byte) (BlessingUpdate, error) {
	r := NewReader(p)
	b := BlessingUpdate{Country: r.U8(), Count: r.U32()}
	if Op(p) == BlessInit {
		b.RemainingMS = r.U32()
	}
	if err := r.Err(); err != nil {
		return b, err
	}
	if b.Country > 1 || r.Remaining() != 0 {
		return b, fmt.Errorf("invalid blessing country or trailing bytes")
	}
	return b, nil
}
```

```go
type BlessingUpdate struct {
	Country            uint8
	Count, RemainingMS uint32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:332</summary>

[Source branch](../../internal/game/state.go#L332)

```go
case proto.BlessInit, proto.CountryKillCount:
		value, err := proto.DecodeBlessing(p)
		if err != nil {
			return fail(err)
		}
		s.Blessing.apply(op, value)
```

</details>

## Opcode 0211

**`0x0211` — BlessInit**

Initializes faction blessing or kill-count status for the client according to the packet variant.

Declarations: [packet.BlessInit](../../server/internal/packet/packet.go#L133), [proto.BlessInit](../../internal/proto/opcodes.go#L117).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildKCStatus (server/internal/world/killcount.go)](../../server/internal/world/killcount.go#L275), [buildBlessInit (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L88)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L332)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildKCStatus — server/internal/world/killcount.go</summary>

[Source definition](../../server/internal/world/killcount.go#L275)

**Field operations in source order** — `w.U8(c)` → `w.U32(count)` → `w.U32(uint32(left))`.

```go
func buildKCStatus(c uint8) []byte {
	kcMu.Lock()
	var count uint32
	var left int64
	if c < 2 {
		count = kcWorld[c].count
		if r := kcWorld[c].resetAt; !r.IsZero() {
			left = max(time.Until(r).Milliseconds(), 0)
		}
	}
	kcMu.Unlock()
	w := packet.New(0x0211)
	w.U8(c)
	w.U32(count)
	w.U32(uint32(left))
	return w.MustFinish()
}
```

</details>

<details><summary>buildBlessInit — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L88)

**Field operations in source order** — `w.U8(faction)` → `w.I32(0)` → `w.U32(0)`.

```go
func buildBlessInit(faction uint8) []byte {
	w := packet.New(packet.BlessInit)
	w.U8(faction)
	w.I32(0)
	w.U32(0)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeBlessing — internal/proto/blessing.go</summary>

[Source definition](../../internal/proto/blessing.go#L12)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()`.

```go
func DecodeBlessing(p []byte) (BlessingUpdate, error) {
	r := NewReader(p)
	b := BlessingUpdate{Country: r.U8(), Count: r.U32()}
	if Op(p) == BlessInit {
		b.RemainingMS = r.U32()
	}
	if err := r.Err(); err != nil {
		return b, err
	}
	if b.Country > 1 || r.Remaining() != 0 {
		return b, fmt.Errorf("invalid blessing country or trailing bytes")
	}
	return b, nil
}
```

```go
type BlessingUpdate struct {
	Country            uint8
	Count, RemainingMS uint32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:332</summary>

[Source branch](../../internal/game/state.go#L332)

```go
case proto.BlessInit, proto.CountryKillCount:
		value, err := proto.DecodeBlessing(p)
		if err != nil {
			return fail(err)
		}
		s.Blessing.apply(op, value)
```

</details>

## Opcode 0212

**`0x0212` — AutoAttackStop**

Stops the player's ongoing auto-attack intent on the world server.

Declarations: [packet.AutoAttackStop](../../server/internal/packet/packet.go#L39), [proto.AutoAttackStop](../../internal/proto/opcodes.go#L23).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L231)

**S→C serializers:** [beginSkill (server/internal/world/skillcast.go)](../../server/internal/world/skillcast.go#L198), [syncVisibility (server/internal/world/visibility.go)](../../server/internal/world/visibility.go#L40)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>beginSkill — server/internal/world/skillcast.go</summary>

[Source definition](../../server/internal/world/skillcast.go#L198)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U32(castTarget)` → `w.U16(k.SkillID)` → `w.U8(k.Level)`.

```go
func (s *Session) beginSkill(op packet.Opcode, k db.CharacterSkill, def *db.SkillDef, target, evolution uint32, p []byte) {
	if !s.attackMovementAllowed() {
		return
	}
	ch := s.char
	number := k.Number
	if def.TargetType == proto.SkillTargetRaid && !proto.SupportsRaidSkillTarget(def.TypeEffect) {
		s.sendSkillMessage(k.SkillID, 317)
		return
	}
	if !def.MobSkill && !s.skillWeaponAllowed(def) {
		s.sendSkillMessage(k.SkillID, msgUnavailableEquipment)
		return
	}
	s.autoAttack = false
	if !s.skillActionReady(def, time.Now()) {
		if evolution == 0 && s.holdSkillUse(def, op, p, time.Now()) {
			return
		}
		s.sendSkillMessage(k.SkillID, 215)
		return
	}
	if kind := formOf(def); kind == proto.FormMonsterCopy || kind == proto.FormDisguise {
		if _, ok := s.copyFormTarget(def, target, false); !ok || !s.canAddEffect(def, ch.ID) {
			s.rejectCopyForm(op, k)
			return
		}
	} else {
		target = s.friendlySkillRecipient(def, target)
	}
	castTime := time.Duration(def.ReadyTime) * 250 * time.Millisecond
	if castTime == 0 {
		s.resolveSkillDefinition(target, k, def, op, nil)
		return
	}
	if s.safeZoneBlocksSkill(def, op, target) {
		s.rejectSafeZoneSkill(k, false)
		return
	}
	if !s.definitionReady(def) {
		s.sendSkillMessage(k.SkillID, 215)
		return
	}
	if !def.MobSkill && !s.previousSkillCooling(def) {
		s.sendSkillMessage(k.SkillID, msgPreviousSkillRequired)
		return
	}
	stats := s.stats()
	if s.cannotAct() || stats.Disabled[min(int(def.Kind), 2)] > 0 {
		s.log.Printf("GX Server World rejected skill use: category disabled skill_id=%d", k.SkillID)
		return
	}
	if sp, mp := s.skillCosts(def, &stats); stats.CurrentMP < mp || stats.CurrentSP < sp {
		s.log.Printf("GX Server World rejected skill use: not enough MP/SP skill_id=%d", k.SkillID)
		return
	}
	castTarget := target
	if def.TypeEffect == typeEffectHeal || def.TypeEffect == typeEffectBuff {
		castTarget = ch.ID
		if def.TargetType == targetTypeOther || def.TargetType == targetTypeOtherAlt {
			targets, _, ok := s.friendlyTargets(def, target)
			if !ok {
				s.sendFriendlySkillFailure(k, def, target)
				return
			}
			castTarget = targets[0].CharacterID
		}
	}
	var pos *[2]float32
	var corpse corpseTarget
	if def.TypeEffect == typeEffectOnce {
		p, ok := s.userSkillTarget(def, target)
		if def.TypeDetail == detailKillSoul {
			corpse = s.soulBurnCorpse(p)
			if corpse.player == nil {
				s.rejectSoulBurn(k)
				return
			}
		}
		if !ok {
			return
		}
		if !s.inUserSkillRange(p, def) {
			s.sendUserSkillRangeFailure(k, p)
			return
		}
		castTarget = p.CharacterID
	} else if op == opUserSkillPvP && (def.TypeEffect == typeEffectAttack || def.TypeEffect == typeEffectDebuff) {
		// A hostile skill on a user: ChkTargetUser before the cast.
		if def.TargetType != targetTypeEnemiesNearCaster {
			p := s.hostileUser(target)
			if p == nil {
				s.send(buildSkillUseResult(packet.SkillUseNoTarget, skillResultNotTarget, ch.ID, 0, k.SkillID, k.Level, 0, 0, 0),
					"0x0511 skill target refused")
				return
			}
			if !s.inUserSkillRange(p, def) {
				s.sendUserSkillRangeFailure(k, p)
				return
			}
			x, z := p.PositionXZ()
			castTarget, pos = p.CharacterID, &[2]float32{x, z}
		}
	} else if (def.TypeEffect == typeEffectAttack || def.TypeEffect == typeEffectDebuff) && castTarget != ch.ID && def.TargetType != targetTypeEnemiesNearCaster {
		if def.TypeEffect == typeEffectDebuff && def.TypeDetail == detailDegeneration {
			s.sendSkillMessage(k.SkillID, 317) // it cannot be cast upon a monster
			return
		}
		mob, ok := MobByID(ch.MapID, target)
		if !ok {
			return
		}
		if mobFriendly(db.MustDefs().Mobs[mob.MobID], s.faction) {
			s.sendSkillMessage(k.SkillID, 317)
			return
		}
		if !s.inSkillRange(&mob, def, &stats) {
			s.sendMobSkillRangeFailure(k, &mob)
			return
		}
		pos = &[2]float32{mob.PosX, mob.PosZ}
	}
	if def.TypeEffect == typeEffectAttack || def.TypeEffect == typeEffectDebuff {
		s.breakCombatForm()
		s.breakStealth()
	}
	s.send(packet.New(packet.AutoAttackStop).MustFinish(), "0x0212 auto attack stop (casting)")
	w := packet.New(packet.SkillCastStarted)
	w.U32(ch.ID)
	w.U32(castTarget)
	w.U16(k.SkillID)
	w.U8(k.Level)
	s.broadcastNear(w.MustFinish(), "0x0510 skill cast started", true)
	if pos == nil {
		pos = &[2]float32{}
	}
	now := time.Now()
	s.lastActionAt = now
	s.cast = &pendingCast{targetMobID: target, number: number, op: op, readyAt: now.Add(castTime), targetPos: pos, corpse: corpse, evolution: evolution}
	s.autoAttack = false
	s.syncPlayerSpeed(false)
	s.log.Printf("GX Server World skill cast started skill_id=%d level=%d cast_time=%s", k.SkillID, k.Level, castTime)
}
```

</details>

<details><summary>syncVisibility — server/internal/world/visibility.go</summary>

[Source definition](../../server/internal/world/visibility.go#L40)

```go
func (s *Session) syncVisibility() {
	p := s.player
	if p == nil {
		return
	}
	hidden, noTarget := s.isAdmin && s.gmConcealed, false
	for _, b := range s.buffs {
		if b.Effect != typeEffectBuff {
			continue
		}
		if b.Detail == 88 {
			hidden = true
		}
		if b.Detail == 89 {
			noTarget = true
		}
	}
	p.mu.Lock()
	gmChanged := p.gmVisible != (!s.isAdmin || !s.gmConcealed)
	p.gmVisible = !s.isAdmin || !s.gmConcealed
	p.mu.Unlock()
	changed := p.hidden.Swap(hidden) != hidden || gmChanged
	p.noMobTarget.Store(hidden || noTarget)
	p.immune.Store(s.invulnerable())
	if changed {
		if hidden {
			s.autoAttack, s.cast = false, nil
			s.send(packet.New(packet.AutoAttackStop).MustFinish(), "stealth attack stop")
		}
		s.refreshUserView()
		frame := p.visibilityPacket()
		s.send(frame, "GX visibility")
		s.sendToViewers(frame, "GX visibility")
	}
}
```

</details>

<details><summary>StopAttackPacket — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L80)

```go
func StopAttackPacket() []byte { return NewWriter(AutoAttackStop).Bytes() }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:231</summary>

[Source branch](../../server/internal/world/dispatch.go#L231)

```go
case packet.AutoAttackStop, packet.TargetClear:
		s.autoAttack = false
```

</details>

## Opcode 0213

**`0x0213` — SetMoney**

Replaces the client's displayed money balance with the server value.

Declarations: [packet.SetMoney](../../server/internal/packet/packet.go#L40), [proto.SetMoney](../../internal/proto/opcodes.go#L24).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildSetMoney (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L101)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1013), [applyInventoryPacket (internal/game/state_inventory_packets.go)](../../internal/game/state_inventory_packets.go#L76), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L169)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSetMoney — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L101)

**Field operations in source order** — `w.U32(money)`.

```go
func buildSetMoney(money uint32) []byte {
	w := packet.New(packet.SetMoney)
	w.U32(money)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L206)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1013</summary>

[Source branch](../../internal/game/state.go#L1013)

```go
case proto.MapAddItem, proto.MapRemoveItem, proto.CharacterItems, proto.ItemBagToBag, proto.WarehouseItemList, proto.AddItem, proto.RemoveItem, proto.SetMoney:
		return s.applyInventoryPacket(p, ev)
```

</details>

<details><summary>applyInventoryPacket — internal/game/state_inventory_packets.go:76</summary>

[Source branch](../../internal/game/state_inventory_packets.go#L76)

```go
case proto.SetMoney:
		money, err := proto.DecodeU32(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.Details.Money = money
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:169</summary>

[Source branch](../../internal/app/system_chat.go#L169)

```go
case proto.SetMoney:
		if s.Details.Money > previousMoney {
			a.systemMessage(3, 53, map[string]string{"b": number(s.Details.Money - previousMoney)})
		}
```

</details>

## Opcode 0214

**`0x0214` — StatsReset**

Updates the client after a character stat reset.

Declarations: [packet.StatsReset](../../server/internal/packet/packet.go#L90), [proto.StatsReset](../../internal/proto/opcodes.go#L73).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildStatsReset (server/internal/world/character.go)](../../server/internal/world/character.go#L447)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L695), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L210)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildStatsReset — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L447)

**Field operations in source order** — `w.U8(1)` → `w.U16(v)`.

```go
func buildStatsReset(statPoint, str, rec, intel, wis, dex, luc uint16) []byte {
	w := packet.New(packet.StatsReset)
	w.U8(1)
	for _, v := range []uint16{statPoint, str, rec, intel, wis, dex, luc} {
		w.U16(v)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeStatReset — internal/proto/stats.go</summary>

[Source definition](../../internal/proto/stats.go#L54)

**Field operations in source order** — `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeStatReset(p []byte) (s StatReset, err error) {
	r := NewReader(p)
	s.Result = r.U8()
	if s.Result != 1 {
		return s, r.Err()
	}
	s.Points, s.Str, s.Rec, s.Int, s.Wis, s.Dex, s.Luc = r.U16(), r.U16(), r.U16(), r.U16(), r.U16(), r.U16(), r.U16()
	return s, r.Err()
}
```

```go
type StatReset struct {
	Result                       uint8
	Points                       uint16
	Str, Rec, Int, Wis, Dex, Luc uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:695</summary>

[Source branch](../../internal/game/state.go#L695)

```go
case proto.StatsReset:
		d, err := proto.DecodeStatReset(p)
		if err != nil {
			return fail(err)
		}
		if d.Result == 1 {
			s.Details.StatPoint = d.Points
			for i, c := range s.Slots {
				if c.ID == s.SelfID {
					c.Str, c.Rec, c.Int, c.Wis, c.Dex, c.Luc = d.Str, d.Rec, d.Int, d.Wis, d.Dex, d.Luc
					s.Slots[i] = c
				}
			}
		}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:210</summary>

[Source branch](../../internal/app/world_packets.go#L210)

```go
if ev.Op == proto.SetStatPoint || ev.Op == proto.StatsReset {
		a.status.pending = false
		if a.statusUI != nil {
			a.statusUI.Clear()
		}
	}
```

</details>

## Opcode 0216

**`0x0216` — UseVehicle**

Requests mount use or dismount and reports or broadcasts the vehicle action.

Declarations: [packet.UseVehicle](../../server/internal/packet/packet.go#L85), [proto.UseVehicle](../../internal/proto/opcodes.go#L68).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L22), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L243)

**S→C serializers:** [vehicleResult (server/internal/world/vehicle.go)](../../server/internal/world/vehicle.go#L108)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L476), [dispatchShortcut (internal/app/revolver.go)](../../internal/app/revolver.go#L467)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>vehicleResult — server/internal/world/vehicle.go</summary>

[Source definition](../../server/internal/world/vehicle.go#L108)

**Field operations in source order** — `w.Bool(ok)` → `w.Bool(on)`.

```go
func (s *Session) vehicleResult(ok, on bool) {
	w := packet.New(packet.UseVehicle)
	w.Bool(ok)
	w.Bool(on)
	s.send(w.MustFinish(), "0x0216 vehicle result")
}
```

</details>

<details><summary>UseVehiclePacket — internal/proto/vehicle.go</summary>

[Source definition](../../internal/proto/vehicle.go#L29)

```go
func UseVehiclePacket() []byte { return NewWriter(UseVehicle).Bytes() }
```

</details>

<details><summary>DecodeVehicleResult — internal/proto/vehicle.go</summary>

[Source definition](../../internal/proto/vehicle.go#L7)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodeVehicleResult(p []byte) (VehicleResult, error) {
	r := NewReader(p)
	v := VehicleResult{Result: r.U8(), On: r.U8()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Result > 1 || v.On > 1 {
		return v, fmt.Errorf("invalid vehicle result")
	}
	return v, nil
}
```

```go
type VehicleResult struct{ Result, On uint8 }
```

</details>

<details><summary>handleUseVehicle — server/internal/world/vehicle.go</summary>

[Source definition](../../server/internal/world/vehicle.go#L134)

**Field operations in source order** — `w.U32(s.char.ID)`.

```go
func (s *Session) handleUseVehicle() {
	if s.char == nil || s.player == nil {
		return
	}
	v := s.player.vehicleState()
	if v.State != proto.VehicleOff {
		s.dismount()
		s.vehicleResult(true, false)
		return
	}
	it, d := s.mountDefinition()
	vehicleMu.Lock()
	cooldown := vehicleCooldowns[s.char.ID]
	vehicleMu.Unlock()
	if !validMount(d) || mountForbiddenMap(s.char.MapID) || s.dead || s.cast != nil || s.player.IsSitting() || s.movement.ladder.Active || s.vehicleBlocked() || time.Now().Before(cooldown) || !canEquip(s.char, d, mountSlot, s.items) {
		s.vehicleResult(false, false)
		return
	}
	s.cancelMove()
	s.autoAttack = false
	s.mountItemUID = it.UID
	s.movement.motion = 0
	s.movement.credit = 0
	vehicleMu.Lock()
	s.player.ride.state = proto.VehicleState{ID: s.char.ID, State: proto.VehicleCasting, Race: s.char.Race, Model: uint8(d.Range), Speed: d.Speed, Seats: d.AttackTime}
	s.player.ride.castEnd = time.Now().Add(vehicleCastDuration)
	vehicleMu.Unlock()
	w := packet.New(packet.Opcode(proto.VehicleCast))
	w.U32(s.char.ID)
	s.send(w.MustFinish(), "0x0217 mount cast")
	s.sendToViewers(w.MustFinish(), "0x0217 mount cast")
	publishVehicle(s.player)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:22</summary>

[Source branch](../../server/internal/world/dispatch.go#L22)

```go
case packet.CharacterMobAutoAttack, packet.CharacterUserAutoAttack, packet.SkillUse, packet.SkillUseNoTarget,
		packet.UseItem, packet.UseVehicle, packet.CharacterMotion, packet.ReturnToTown:
		s.cancelTravelCast()
		s.logoutAt = time.Time{}
```

</details>

<details><summary>dispatch — server/internal/world/dispatch.go:243</summary>

[Source branch](../../server/internal/world/dispatch.go#L243)

```go
case packet.UseVehicle:
		s.handleUseVehicle()
```

</details>

<details><summary>Apply — internal/game/state.go:476</summary>

[Source branch](../../internal/game/state.go#L476)

```go
case proto.UseVehicle:
		result, err := proto.DecodeVehicleResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastVehicle = result
		s.VehicleSerial++
		if result.Result == 1 && !s.Self.VehicleKnown {
			s.Self.Mounted = !s.Self.Mounted
			s.vehicleShapeExpected = true
		}
```

</details>

<details><summary>dispatchShortcut — internal/app/revolver.go:467</summary>

[Source branch](../../internal/app/revolver.go#L467)

```go
if proto.Op(p) == proto.UseVehicle {
		a.requestVehicle()
		return true
	}
```

</details>

## Opcode 0217

**`0x0217` — VehicleCast**

Notifies the client that a mount summon cast has begun.

Declarations: [proto.VehicleCast](../../internal/proto/mount_state.go#L8).

Source notes: Native requests and invitation messages. 0x021C is also the server's passenger attachment notification; direction determines its layout.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [handleUseVehicle (server/internal/world/vehicle.go)](../../server/internal/world/vehicle.go#L134)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L472)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleUseVehicle — server/internal/world/vehicle.go</summary>

[Source definition](../../server/internal/world/vehicle.go#L134)

**Field operations in source order** — `w.U32(s.char.ID)`.

```go
func (s *Session) handleUseVehicle() {
	if s.char == nil || s.player == nil {
		return
	}
	v := s.player.vehicleState()
	if v.State != proto.VehicleOff {
		s.dismount()
		s.vehicleResult(true, false)
		return
	}
	it, d := s.mountDefinition()
	vehicleMu.Lock()
	cooldown := vehicleCooldowns[s.char.ID]
	vehicleMu.Unlock()
	if !validMount(d) || mountForbiddenMap(s.char.MapID) || s.dead || s.cast != nil || s.player.IsSitting() || s.movement.ladder.Active || s.vehicleBlocked() || time.Now().Before(cooldown) || !canEquip(s.char, d, mountSlot, s.items) {
		s.vehicleResult(false, false)
		return
	}
	s.cancelMove()
	s.autoAttack = false
	s.mountItemUID = it.UID
	s.movement.motion = 0
	s.movement.credit = 0
	vehicleMu.Lock()
	s.player.ride.state = proto.VehicleState{ID: s.char.ID, State: proto.VehicleCasting, Race: s.char.Race, Model: uint8(d.Range), Speed: d.Speed, Seats: d.AttackTime}
	s.player.ride.castEnd = time.Now().Add(vehicleCastDuration)
	vehicleMu.Unlock()
	w := packet.New(packet.Opcode(proto.VehicleCast))
	w.U32(s.char.ID)
	s.send(w.MustFinish(), "0x0217 mount cast")
	s.sendToViewers(w.MustFinish(), "0x0217 mount cast")
	publishVehicle(s.player)
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:472</summary>

[Source branch](../../internal/game/state.go#L472)

```go
case proto.VehicleCast:
```

</details>

## Opcode 0218

**`0x0218` — PvPRewardStatus**

Requests PvP reward status and returns the reward progress.

Declarations: [proto.PvPRewardStatus](../../internal/proto/pvp_reward.go#L10).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L124)

**S→C serializers:** [buildPvPRewardStatus (server/internal/world/pvpreward.go)](../../server/internal/world/pvpreward.go#L46)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L338), [confirmedPvPReward (internal/app/pvp_rewards.go)](../../internal/app/pvp_rewards.go#L53)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildPvPRewardStatus — server/internal/world/pvpreward.go</summary>

[Source definition](../../server/internal/world/pvpreward.go#L46)

**Field operations in source order** — `w.U8(min(ch.KillLevel, pvprank.RewardCount) + 1)` → `w.U8(min(ch.DeadLevel, pvprank.RewardCount) + 1)`.

```go
func buildPvPRewardStatus(ch *db.Character) []byte {
	w := packet.New(packet.Opcode(proto.PvPRewardStatus))
	w.U8(min(ch.KillLevel, pvprank.RewardCount) + 1)
	w.U8(min(ch.DeadLevel, pvprank.RewardCount) + 1)
	return w.MustFinish()
}
```

</details>

<details><summary>sendPvPReward — internal/app/pvp_rewards.go</summary>

[Source definition](../../internal/app/pvp_rewards.go#L37)

```go
func (a *App) sendPvPReward(op proto.Opcode) {
	if a.world == nil {
		return
	}
	if err := a.world.Send(proto.NewWriter(op).Bytes()); err != nil {
		a.backToLoginID(12172)
		return
	}
	a.pvpReward.pending, a.pvpReward.deadline = op, a.clock+10
}
```

</details>

<details><summary>DecodePvPRewards — internal/proto/pvp_reward.go</summary>

[Source definition](../../internal/proto/pvp_reward.go#L26)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodePvPRewards(p []byte) (PvPRewards, error) {
	r := NewReader(p)
	v := PvPRewards{KillStage: r.U8(), DeathStage: r.U8(), Known: true}
	if err := r.Err(); err != nil {
		return v, err
	}
	if r.Remaining() != 0 || v.KillStage < 1 || v.KillStage > PvPRewardFinishedStage || v.DeathStage < 1 || v.DeathStage > PvPRewardFinishedStage {
		return v, fmt.Errorf("invalid PvP reward stages")
	}
	return v, nil
}
```

```go
type PvPRewards struct {
	KillStage, DeathStage uint8
	Known                 bool
}
```

</details>

<details><summary>handlePvPReward — server/internal/world/pvpreward.go</summary>

[Source definition](../../server/internal/world/pvpreward.go#L12)

**Field operations in source order** — `w.U8(1)` → `w.U8(0)` → `w.U32(value)` → `w.U8(uint8(value))`.

```go
func (s *Session) handlePvPReward(op packet.Opcode, p []byte) {
	ch := s.char
	if len(p) != 2 || ch == nil || ch.Level < 16 {
		return
	}
	if op == packet.Opcode(proto.PvPRewardStatus) {
		s.send(buildPvPRewardStatus(ch), "0x0218 PvP reward stages")
		return
	}
	death := op == packet.Opcode(proto.PvPRewardDeath)
	next, value, ok := claimPvPReward(*ch, death)
	if ok {
		if err := db.SaveCharacter(&next); err != nil {
			s.log.Printf("GX Server World PvP reward save failed character_id=%d: %v", ch.ID, err)
			ok, value = false, 0
		} else {
			*ch = next
			s.syncPlayer()
		}
	}
	w := packet.New(op)
	if ok {
		w.U8(1)
	} else {
		w.U8(0)
	}
	if death {
		w.U32(value)
	} else {
		w.U8(uint8(value))
	}
	s.send(w.MustFinish(), "PvP reward result")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:124</summary>

[Source branch](../../server/internal/world/dispatch.go#L124)

```go
case packet.Opcode(proto.PvPRewardStatus), packet.Opcode(proto.PvPRewardKill), packet.Opcode(proto.PvPRewardDeath):
		s.handlePvPReward(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:338</summary>

[Source branch](../../internal/game/state.go#L338)

```go
case proto.PvPRewardStatus:
		value, err := proto.DecodePvPRewards(p)
		if err != nil {
			return fail(err)
		}
		s.PvPRewards = value
```

</details>

<details><summary>confirmedPvPReward — internal/app/pvp_rewards.go:53</summary>

[Source branch](../../internal/app/pvp_rewards.go#L53)

```go
if op == proto.PvPRewardStatus {
		return
	}
```

</details>

## Opcode 0219

**`0x0219` — PvPRewardKill**

Claims the next eligible PvP kill reward. The request is empty. The reply contains a success byte and a one-byte reward value.

Declarations: [proto.PvPRewardKill](../../internal/proto/pvp_reward.go#L11).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L124)

**S→C serializers:** [handlePvPReward (server/internal/world/pvpreward.go)](../../server/internal/world/pvpreward.go#L12)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L344), [confirmedPvPReward (internal/app/pvp_rewards.go)](../../internal/app/pvp_rewards.go#L57)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handlePvPReward — server/internal/world/pvpreward.go</summary>

[Source definition](../../server/internal/world/pvpreward.go#L12)

**Field operations in source order** — `w.U8(1)` → `w.U8(0)` → `w.U32(value)` → `w.U8(uint8(value))`.

```go
func (s *Session) handlePvPReward(op packet.Opcode, p []byte) {
	ch := s.char
	if len(p) != 2 || ch == nil || ch.Level < 16 {
		return
	}
	if op == packet.Opcode(proto.PvPRewardStatus) {
		s.send(buildPvPRewardStatus(ch), "0x0218 PvP reward stages")
		return
	}
	death := op == packet.Opcode(proto.PvPRewardDeath)
	next, value, ok := claimPvPReward(*ch, death)
	if ok {
		if err := db.SaveCharacter(&next); err != nil {
			s.log.Printf("GX Server World PvP reward save failed character_id=%d: %v", ch.ID, err)
			ok, value = false, 0
		} else {
			*ch = next
			s.syncPlayer()
		}
	}
	w := packet.New(op)
	if ok {
		w.U8(1)
	} else {
		w.U8(0)
	}
	if death {
		w.U32(value)
	} else {
		w.U8(uint8(value))
	}
	s.send(w.MustFinish(), "PvP reward result")
}
```

</details>

<details><summary>DecodePvPRewardResult — internal/proto/pvp_reward.go</summary>

[Source definition](../../internal/proto/pvp_reward.go#L39)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U8()`.

```go
func DecodePvPRewardResult(p []byte, death bool) (PvPRewardResult, error) {
	r := NewReader(p)
	result := r.U8()
	v := PvPRewardResult{OK: result == 1}
	if death {
		v.Value = r.U32()
	} else {
		v.Value = uint32(r.U8())
	}
	if err := r.Err(); err != nil {
		return v, err
	}
	if result > 1 || r.Remaining() != 0 {
		return v, fmt.Errorf("invalid PvP reward result")
	}
	return v, nil
}
```

```go
type PvPRewardResult struct {
	OK    bool
	Value uint32
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:124</summary>

[Source branch](../../server/internal/world/dispatch.go#L124)

```go
case packet.Opcode(proto.PvPRewardStatus), packet.Opcode(proto.PvPRewardKill), packet.Opcode(proto.PvPRewardDeath):
		s.handlePvPReward(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:344</summary>

[Source branch](../../internal/game/state.go#L344)

```go
case proto.PvPRewardKill, proto.PvPRewardDeath:
		value, err := proto.DecodePvPRewardResult(p, op == proto.PvPRewardDeath)
		if err != nil {
			return fail(err)
		}
		s.LastPvPReward = value
		if value.OK {
			if op == proto.PvPRewardKill {
				s.Details.StatPoint += uint16(value.Value)
				if s.PvPRewards.KillStage < proto.PvPRewardFinishedStage {
					s.PvPRewards.KillStage++
				}
			} else {
				s.Details.Money = uint32(min(uint64(s.Details.Money)+uint64(value.Value), uint64(^uint32(0))))
				if s.PvPRewards.DeathStage < proto.PvPRewardFinishedStage {
					s.PvPRewards.DeathStage++
				}
			}
		}
```

</details>

<details><summary>confirmedPvPReward — internal/app/pvp_rewards.go:57</summary>

[Source branch](../../internal/app/pvp_rewards.go#L57)

```go
if v.OK && op == proto.PvPRewardKill {
		a.questMessage(a.msg.Format(5349, map[string]string{"b": fmt.Sprint(v.Value)}))
	}
```

</details>

## Opcode 021a

**`0x021A` — PvPRewardDeath**

Claims the next eligible PvP death reward. The request is empty. The reply contains a success byte and a four-byte reward value.

Declarations: [proto.PvPRewardDeath](../../internal/proto/pvp_reward.go#L12).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L124)

**S→C serializers:** [handlePvPReward (server/internal/world/pvpreward.go)](../../server/internal/world/pvpreward.go#L12)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L344), [confirmedPvPReward (internal/app/pvp_rewards.go)](../../internal/app/pvp_rewards.go#L59)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handlePvPReward — server/internal/world/pvpreward.go</summary>

[Source definition](../../server/internal/world/pvpreward.go#L12)

**Field operations in source order** — `w.U8(1)` → `w.U8(0)` → `w.U32(value)` → `w.U8(uint8(value))`.

```go
func (s *Session) handlePvPReward(op packet.Opcode, p []byte) {
	ch := s.char
	if len(p) != 2 || ch == nil || ch.Level < 16 {
		return
	}
	if op == packet.Opcode(proto.PvPRewardStatus) {
		s.send(buildPvPRewardStatus(ch), "0x0218 PvP reward stages")
		return
	}
	death := op == packet.Opcode(proto.PvPRewardDeath)
	next, value, ok := claimPvPReward(*ch, death)
	if ok {
		if err := db.SaveCharacter(&next); err != nil {
			s.log.Printf("GX Server World PvP reward save failed character_id=%d: %v", ch.ID, err)
			ok, value = false, 0
		} else {
			*ch = next
			s.syncPlayer()
		}
	}
	w := packet.New(op)
	if ok {
		w.U8(1)
	} else {
		w.U8(0)
	}
	if death {
		w.U32(value)
	} else {
		w.U8(uint8(value))
	}
	s.send(w.MustFinish(), "PvP reward result")
}
```

</details>

<details><summary>DecodePvPRewardResult — internal/proto/pvp_reward.go</summary>

[Source definition](../../internal/proto/pvp_reward.go#L39)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U8()`.

```go
func DecodePvPRewardResult(p []byte, death bool) (PvPRewardResult, error) {
	r := NewReader(p)
	result := r.U8()
	v := PvPRewardResult{OK: result == 1}
	if death {
		v.Value = r.U32()
	} else {
		v.Value = uint32(r.U8())
	}
	if err := r.Err(); err != nil {
		return v, err
	}
	if result > 1 || r.Remaining() != 0 {
		return v, fmt.Errorf("invalid PvP reward result")
	}
	return v, nil
}
```

```go
type PvPRewardResult struct {
	OK    bool
	Value uint32
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:124</summary>

[Source branch](../../server/internal/world/dispatch.go#L124)

```go
case packet.Opcode(proto.PvPRewardStatus), packet.Opcode(proto.PvPRewardKill), packet.Opcode(proto.PvPRewardDeath):
		s.handlePvPReward(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:344</summary>

[Source branch](../../internal/game/state.go#L344)

```go
case proto.PvPRewardKill, proto.PvPRewardDeath:
		value, err := proto.DecodePvPRewardResult(p, op == proto.PvPRewardDeath)
		if err != nil {
			return fail(err)
		}
		s.LastPvPReward = value
		if value.OK {
			if op == proto.PvPRewardKill {
				s.Details.StatPoint += uint16(value.Value)
				if s.PvPRewards.KillStage < proto.PvPRewardFinishedStage {
					s.PvPRewards.KillStage++
				}
			} else {
				s.Details.Money = uint32(min(uint64(s.Details.Money)+uint64(value.Value), uint64(^uint32(0))))
				if s.PvPRewards.DeathStage < proto.PvPRewardFinishedStage {
					s.PvPRewards.DeathStage++
				}
			}
		}
```

</details>

<details><summary>confirmedPvPReward — internal/app/pvp_rewards.go:59</summary>

[Source branch](../../internal/app/pvp_rewards.go#L59)

```go
if v.OK && op == proto.PvPRewardDeath {
		a.questMessage(a.msg.Format(53, map[string]string{"b": fmt.Sprint(v.Value)}))
	}
```

</details>

## Opcode 021c

**`0x021C` — VehicleLeave**

Requests leaving a shared vehicle and handles the passenger leaving on the client.

Declarations: [proto.VehicleLeave](../../internal/proto/mount_state.go#L9).

Source notes: Native requests and invitation messages. 0x021C is also the server's passenger attachment notification; direction determines its layout.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L249)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L474)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>VehicleLeavePacket — internal/proto/mount_state.go</summary>

[Source definition](../../internal/proto/mount_state.go#L72)

```go
func VehicleLeavePacket() []byte { return NewWriter(VehicleLeave).Bytes() }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:249</summary>

[Source branch](../../server/internal/world/dispatch.go#L249)

```go
case packet.Opcode(proto.VehicleLeave):
		s.dismount()
```

</details>

<details><summary>Apply — internal/game/state.go:474</summary>

[Source branch](../../internal/game/state.go#L474)

```go
case proto.VehicleLeave:
```

</details>

## Opcode 021d

**`0x021D` — VehicleInvite**

Invites a second player onto a shared vehicle and delivers the invitation prompt.

Declarations: [proto.VehicleInvite](../../internal/proto/mount_state.go#L10).

Source notes: Native requests and invitation messages. 0x021C is also the server's passenger attachment notification; direction determines its layout.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L245)

**S→C serializers:** [handleVehicleInvite (server/internal/world/vehicle.go)](../../server/internal/world/vehicle.go#L279)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L458)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleVehicleInvite — server/internal/world/vehicle.go</summary>

[Source definition](../../server/internal/world/vehicle.go#L279)

**Field operations in source order** — `packet.U32(packetData[2:])` → `w.U32(a.CharacterID)`.

```go
func (s *Session) handleVehicleInvite(packetData []byte) {
	if s.player == nil || len(packetData) != 6 {
		return
	}
	id, _ := packet.U32(packetData[2:])
	other := FindPlayerByID(id)
	if s.cast != nil || s.dead || s.vehicleBlocked() || !vehicleNear(s.player, other) || !s.player.canSee(other) {
		vehicleReply(s.player, 2)
		return
	}
	vehicleMu.Lock()
	a, b := s.player, other
	driver := a
	if a.ride.state.State == proto.VehicleOff && b.ride.state.State == proto.VehicleDriver {
		driver = b
	}
	passenger := b
	if driver == b {
		passenger = a
	}
	now := time.Now()
	valid := driver.ride.state.State == proto.VehicleDriver && driver.ride.state.Seats == 2 && driver.ride.state.Passenger == 0 && passenger.ride.state.State == proto.VehicleOff && passenger.formLook.Load() == nil && !(a.ride.inviteTo != 0 && now.Before(a.ride.inviteEnd)) && !(b.ride.inviteFrom != 0 && now.Before(b.ride.inviteEnd))
	if valid {
		a.ride.inviteTo = b.CharacterID
		a.ride.inviteEnd = now.Add(30 * time.Second)
		b.ride.inviteFrom = a.CharacterID
		b.ride.inviteDriver = driver.CharacterID
		b.ride.inviteEnd = a.ride.inviteEnd
	}
	vehicleMu.Unlock()
	if !valid {
		vehicleReply(a, 2)
		return
	}
	w := packet.New(packet.Opcode(proto.VehicleInvite))
	w.U32(a.CharacterID)
	b.Send(w.MustFinish(), "0x021D go together invitation")
}
```

</details>

<details><summary>VehicleInvitePacket — internal/proto/mount_state.go</summary>

[Source definition](../../internal/proto/mount_state.go#L56)

**Field operations in source order** — `w.U32(id)`.

```go
func VehicleInvitePacket(id uint32) []byte {
	w := NewWriter(VehicleInvite)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:245</summary>

[Source branch](../../server/internal/world/dispatch.go#L245)

```go
case packet.Opcode(proto.VehicleInvite):
		s.handleVehicleInvite(p)
```

</details>

<details><summary>Apply — internal/game/state.go:458</summary>

[Source branch](../../internal/game/state.go#L458)

```go
case proto.VehicleInvite:
		r := proto.NewReader(p)
		s.VehicleInviteID = r.U32()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		s.VehicleInviteSerial++
```

</details>

## Opcode 021e

**`0x021E` — VehicleAnswer**

Responds to a vehicle invitation and reports the outcome.

Declarations: [proto.VehicleAnswer](../../internal/proto/mount_state.go#L11).

Source notes: Native requests and invitation messages. 0x021C is also the server's passenger attachment notification; direction determines its layout.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L247)

**S→C serializers:** [vehicleReply (server/internal/world/vehicle.go)](../../server/internal/world/vehicle.go#L272)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L465)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>vehicleReply — server/internal/world/vehicle.go</summary>

[Source definition](../../server/internal/world/vehicle.go#L272)

**Field operations in source order** — `w.U8(code)`.

```go
func vehicleReply(p *ConnectedPlayer, code uint8) {
	if p != nil {
		w := packet.New(packet.Opcode(proto.VehicleAnswer))
		w.U8(code)
		p.Send(w.MustFinish(), "0x021E vehicle answer")
	}
}
```

</details>

<details><summary>VehicleAnswerPacket — internal/proto/mount_state.go</summary>

[Source definition](../../internal/proto/mount_state.go#L63)

**Field operations in source order** — `w.U8(0)` → `w.U8(1)`.

```go
func VehicleAnswerPacket(accept bool) []byte {
	w := NewWriter(VehicleAnswer)
	if accept {
		w.U8(0)
	} else {
		w.U8(1)
	}
	return w.Bytes()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:247</summary>

[Source branch](../../server/internal/world/dispatch.go#L247)

```go
case packet.Opcode(proto.VehicleAnswer):
		s.handleVehicleAnswer(p)
```

</details>

<details><summary>Apply — internal/game/state.go:465</summary>

[Source branch](../../internal/game/state.go#L465)

```go
case proto.VehicleAnswer:
		r := proto.NewReader(p)
		s.VehicleReply = r.U8()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		s.VehicleReplySerial++
```

</details>

## Opcode 0225

**`0x0225` — TeleportSavePositionList**

Sends the saved teleport position list from the world.

Declarations: [packet.TeleportSavePositionList](../../server/internal/packet/packet.go#L132), [proto.TeleportSavePositionList](../../internal/proto/opcodes.go#L116).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildZeroCount (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L82)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildZeroCount — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L82)

**Field operations in source order** — `w.U8(0)`.

```go
func buildZeroCount(op packet.Opcode) []byte {
	w := packet.New(op)
	w.U8(0)
	return w.MustFinish()
}
```

</details>

## Opcode 0226

**`0x0226` — ChangeAppearance**

Requests an appearance change and reports the resulting appearance or failure.

Declarations: [packet.ChangeAppearance](../../server/internal/packet/packet.go#L97), [proto.ChangeAppearance](../../internal/proto/opcodes.go#L80).

Source notes: Request bag,slot,hair,face,height,sex:u8; reply charId:u32,hair,face,height,sex:u8.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L87)

**S→C serializers:** [buildChangeAppearance (server/internal/world/character.go)](../../server/internal/world/character.go#L585)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1311), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L54), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L49), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L93), [applyInventoryFeedback (internal/app/world_packets.go)](../../internal/app/world_packets.go#L336)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildChangeAppearance — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L585)

**Field operations in source order** — `w.U32(characterID)` → `w.Bytes([]byte{hair, face, height, sex})`.

```go
func buildChangeAppearance(characterID uint32, hair, face, height, sex uint8) []byte {
	w := packet.New(packet.ChangeAppearance)
	w.U32(characterID)
	w.Bytes([]byte{hair, face, height, sex})
	return w.MustFinish()
}
```

</details>

<details><summary>ChangeAppearancePacket — internal/proto/entities.go</summary>

[Source definition](../../internal/proto/entities.go#L12)

**Field operations in source order** — `w.U8(bag)` → `w.U8(slot)` → `w.U8(hair)` → `w.U8(face)` → `w.U8(height)` → `w.U8(gender)`.

```go
func ChangeAppearancePacket(bag, slot, hair, face, height, gender uint8) []byte {
	w := NewWriter(ChangeAppearance)
	w.U8(bag)
	w.U8(slot)
	w.U8(hair)
	w.U8(face)
	w.U8(height)
	w.U8(gender)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeAppearanceChange — internal/proto/entities.go</summary>

[Source definition](../../internal/proto/entities.go#L23)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()`.

```go
func DecodeAppearanceChange(p []byte) (m AppearanceChange, err error) {
	r := NewReader(p)
	m.ID = r.U32()
	m.Hair, m.Face, m.Height, m.Gender = r.U8(), r.U8(), r.U8(), r.U8()
	return m, r.Err()
}
```

```go
type AppearanceChange struct {
	ID                         uint32
	Hair, Face, Height, Gender uint8
}
```

</details>

<details><summary>handleChangeAppearance — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L476)

```go
func (s *Session) handleChangeAppearance(p []byte) {
	if len(p) < 8 || s.char == nil {
		return
	}
	ch := s.char
	bag, slot, hair, face, height, sex := p[2], p[3], p[4], p[5], p[6], p[7]
	if !isValidItemPosition(bag, slot) {
		return
	}
	i := findItem(s.items, bag, slot)
	if i < 0 || s.items[i].Count == 0 || !isConsumableType(s.items[i].Type) {
		return
	}
	def := db.MustDefs().Item(s.items[i].Type, s.items[i].TypeID)
	if def == nil || (def.Special != specialChangeAppearance && def.Special != specialChangeSex) {
		return
	}
	newSex := ch.Gender
	if def.Special == specialChangeSex {
		if sex > 1 {
			return
		}
		newSex = sex
		if s.genderRestrictedEquipment() {
			// Client 0x56b820 (opcode 0x0228) shows SysMsg 862.
			s.send(packet.New(packet.ChangeSexDenied).MustFinish(), "0x0228 change sex denied")
			return
		}
	}
	ch.Hair, ch.Face, ch.Height, ch.Gender = hair, face, height, newSex
	if err := db.SaveAppearance(ch.ID, hair, face, height, newSex); err != nil {
		s.log.Printf("GX Server World failed to save appearance: %v", err)
		return
	}
	res, err := s.consumeOne(i)
	if err != nil {
		s.log.Printf("GX Server World failed to consume item: %v", err)
	}
	s.syncPlayer()
	s.log.Printf("GX Server World change appearance character_id=%d hair=%d face=%d height=%d sex=%d", ch.ID, hair, face, height, newSex)
	s.send(buildUseItemResult(ch.ID, &res), "0x050A use item (change appearance)")
	frame := buildChangeAppearance(ch.ID, hair, face, height, newSex)
	s.broadcastNear(frame, "0x0226 change appearance", true)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:87</summary>

[Source branch](../../server/internal/world/dispatch.go#L87)

```go
case packet.ChangeAppearance:
		s.handleChangeAppearance(p)
```

</details>

<details><summary>Apply — internal/game/state.go:1311</summary>

[Source branch](../../internal/game/state.go#L1311)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:54</summary>

[Source branch](../../internal/game/state_entities_packets.go#L54)

```go
case proto.ChangeAppearance:
		m, err := proto.DecodeAppearanceChange(p)
		if err != nil {
			return ev.packetError(err)
		}
		if m.ID == s.SelfID {
			for slot, c := range s.Slots {
				if c.ID == m.ID {
					if c.Gender != m.Gender {
						s.QuestMapRevision++
					}
					c.Hair, c.Face, c.Height, c.Gender = m.Hair, m.Face, m.Height, m.Gender
					s.Slots[slot] = c
				}
			}
		}
		e := s.Entities[m.ID]
		if m.ID == s.SelfID {
			e = &s.Self
		}
		if e != nil && e.Shape != nil {
			shape := *e.Shape
			shape.Hair, shape.Face, shape.Height, shape.Gender = m.Hair, m.Face, m.Height, m.Gender
			e.Shape = &shape
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:49</summary>

[Source branch](../../internal/app/combat_animation.go#L49)

```go
case proto.ChangeAppearance:
		// 0x56b840: ch_maready02.wav (range 10) and effect type 209
		// (DA_target_commercialB.EFT) on the character that changed.
		if m, err := proto.DecodeAppearanceChange(p); err == nil {
			a.appearanceChanged(m.ID)
		}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:93</summary>

[Source branch](../../internal/app/world_packets.go#L93)

```go
if proto.Op(p) == proto.ItemBagToBag || proto.Op(p) == proto.ChangeAppearance || proto.Op(p) == proto.EnchantAdd || proto.Op(p) == proto.CloakAdd || proto.Op(p) == proto.CloakRemove {
		if slot, ok := a.selfSlot(); ok {
			previousAppearance = a.appearance(&slot)
		}
	}
```

</details>

<details><summary>applyInventoryFeedback — internal/app/world_packets.go:336</summary>

[Source branch](../../internal/app/world_packets.go#L336)

```go
if (op == proto.ChangeAppearance || op == proto.EnchantAdd || op == proto.CloakAdd || op == proto.CloakRemove) && a.wv != nil {
		if slot, ok := a.selfSlot(); ok && a.appearance(&slot) != previousAppearance {
			a.refreshSelf(a.wv)
		}
	}
```

</details>

## Opcode 0228

**`0x0228` — ChangeSexDenied**

Reports that a sex change was denied.

Declarations: [packet.ChangeSexDenied](../../server/internal/packet/packet.go#L98), [proto.ChangeSexDenied](../../internal/proto/opcodes.go#L81).

Source notes: empty; SysMsg 862, Game.exe 0x56b820

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [handleChangeAppearance (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L476)

**Client receive paths:** [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L94)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleChangeAppearance — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L476)

```go
func (s *Session) handleChangeAppearance(p []byte) {
	if len(p) < 8 || s.char == nil {
		return
	}
	ch := s.char
	bag, slot, hair, face, height, sex := p[2], p[3], p[4], p[5], p[6], p[7]
	if !isValidItemPosition(bag, slot) {
		return
	}
	i := findItem(s.items, bag, slot)
	if i < 0 || s.items[i].Count == 0 || !isConsumableType(s.items[i].Type) {
		return
	}
	def := db.MustDefs().Item(s.items[i].Type, s.items[i].TypeID)
	if def == nil || (def.Special != specialChangeAppearance && def.Special != specialChangeSex) {
		return
	}
	newSex := ch.Gender
	if def.Special == specialChangeSex {
		if sex > 1 {
			return
		}
		newSex = sex
		if s.genderRestrictedEquipment() {
			// Client 0x56b820 (opcode 0x0228) shows SysMsg 862.
			s.send(packet.New(packet.ChangeSexDenied).MustFinish(), "0x0228 change sex denied")
			return
		}
	}
	ch.Hair, ch.Face, ch.Height, ch.Gender = hair, face, height, newSex
	if err := db.SaveAppearance(ch.ID, hair, face, height, newSex); err != nil {
		s.log.Printf("GX Server World failed to save appearance: %v", err)
		return
	}
	res, err := s.consumeOne(i)
	if err != nil {
		s.log.Printf("GX Server World failed to consume item: %v", err)
	}
	s.syncPlayer()
	s.log.Printf("GX Server World change appearance character_id=%d hair=%d face=%d height=%d sex=%d", ch.ID, hair, face, height, newSex)
	s.send(buildUseItemResult(ch.ID, &res), "0x050A use item (change appearance)")
	frame := buildChangeAppearance(ch.ID, hair, face, height, newSex)
	s.broadcastNear(frame, "0x0226 change appearance", true)
}
```

</details>

### Dispatch and client processing

<details><summary>confirmedSystemChat — internal/app/system_chat.go:94</summary>

[Source branch](../../internal/app/system_chat.go#L94)

```go
case proto.ChangeSexDenied:
		// 0x56b820: SysMsg 862 in style 17; the request is over.
		a.inventory.pending = false
		a.systemMessage(17, 862, nil)
```

</details>
