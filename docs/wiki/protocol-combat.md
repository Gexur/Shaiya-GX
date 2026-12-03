# Protocol: Combat, skills and character resources

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x0501`](#opcode-0501) | CharacterMove |
| [`0x0502`](#opcode-0502) | CharacterUserAutoAttack |
| [`0x0503`](#opcode-0503) | CharacterMobAutoAttack |
| [`0x0504`](#opcode-0504) | CharacterDeath |
| [`0x0505`](#opcode-0505) | CharacterReviveHitpoints |
| [`0x0506`](#opcode-0506) | CharacterMotion |
| [`0x0507`](#opcode-0507) | CharacterEquipment |
| [`0x0508`](#opcode-0508) | LevelUpSelf |
| [`0x050A`](#opcode-050a) | UseItem |
| [`0x050B`](#opcode-050b) | CharacterMaxEnergy |
| [`0x050C`](#opcode-050c) | SkillUsedSpMp |
| [`0x050D`](#opcode-050d) | BuffAdd |
| [`0x050E`](#opcode-050e) | BuffRemove |
| [`0x050F`](#opcode-050f) | SkillKeep |
| [`0x0510`](#opcode-0510) | SkillCastStarted |
| [`0x0511`](#opcode-0511) | SkillUseNoTarget |
| [`0x0512`](#opcode-0512) | SkillUserDrain |
| [`0x0513`](#opcode-0513) | SkillPartyMember |
| [`0x0514`](#opcode-0514) | SkillUserExtraDamage |
| [`0x0515`](#opcode-0515) | SkillUserReflectedDamage |
| [`0x0517`](#opcode-0517) | SkillUse |
| [`0x0518`](#opcode-0518) | SkillMobDrain |
| [`0x0519`](#opcode-0519) | SkillMobOther |
| [`0x051A`](#opcode-051a) | SkillExtraDamage |
| [`0x051B`](#opcode-051b) | SkillMobReflectedDamage |
| [`0x051C`](#opcode-051c) | CharacterDeathState |
| [`0x051D`](#opcode-051d) | CharacterMountShape |
| [`0x051E`](#opcode-051e) | LevelUpOther |
| [`0x051F`](#opcode-051f) | CharacterMaxHpMpSp |
| [`0x0520`](#opcode-0520) | PartyBadge |
| [`0x0521`](#opcode-0521) | CharacterCurrentHitpoints |
| [`0x0522`](#opcode-0522) | CharacterPvPKills |
| [`0x0523`](#opcode-0523) | ShopBubble |
| [`0x0526`](#opcode-0526) | CharacterAdditionalStats |
| [`0x0551`](#opcode-0551) | CharacterResurrect |
| [`0x0553`](#opcode-0553) | ResurrectRequest |
| [`0x0554`](#opcode-0554) | ItemRepair |
| [`0x0556`](#opcode-0556) | ReturnToTown |
| [`0x0558`](#opcode-0558) | SkillDetectInfo |

## Opcode 0501

**`0x0501` — CharacterMove**

Accepts client movement input and broadcasts character movement state to observers.

Declarations: [packet.CharacterMove](../../server/internal/packet/packet.go#L100), [proto.CharacterMove](../../internal/proto/opcodes.go#L83).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L215)

**S→C serializers:** [buildCharacterMove (server/internal/world/character.go)](../../server/internal/world/character.go#L522)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1311), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L112), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L142), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L49), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L292), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L337)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterMove — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L522)

**Field operations in source order** — `w.U32(charID(ch))` → `w.U8(motion)` → `w.U16(direction)` → `w.F32(x)` → `w.F32(y)` → `w.F32(z)`.

```go
func buildCharacterMove(ch *db.Character, motion uint8, direction uint16) []byte {
	x, y, z := charPos(ch)
	w := packet.New(packet.CharacterMove)
	w.U32(charID(ch))
	w.U8(motion)
	w.U16(direction)
	w.F32(x)
	w.F32(y)
	w.F32(z)
	return w.MustFinish()
}
```

</details>

<details><summary>MovePacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L80)

**Field operations in source order** — `w.U8(motion)` → `w.U16(dir)` → `w.F32(x)` → `w.F32(y)` → `w.F32(z)`.

```go
func MovePacket(motion uint8, dir uint16, x, y, z float32) []byte {
	for _, v := range []float32{x, y, z} {
		if v != v || v > 3.4e38 || v < -3.4e38 {
			return nil
		}
	}
	w := NewWriter(CharacterMove)
	w.U8(motion)
	w.U16(dir)
	w.F32(x)
	w.F32(y)
	w.F32(z)
	return w.Bytes()
}
```

</details>

<details><summary>CastInterruptingMotion — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L418)

```go
func CastInterruptingMotion(motion uint8) bool {
	return motion&0x3f != 0 && motion&MotionFlag80 == 0
}
```

</details>

<details><summary>DecodeUserMove — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L257)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U16()` → `r.F32()` → `r.F32()` → `r.F32()`.

```go
func DecodeUserMove(p []byte) (m UserMove, err error) {
	r := NewReader(p)
	m.ID, m.Motion, m.Dir = r.U32(), r.U8(), r.U16()
	m.X, m.Y, m.Z = r.F32(), r.F32(), r.F32()
	return m, r.Err()
}
```

```go
type UserMove struct {
	ID      uint32
	Motion  uint8
	Dir     uint16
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

<details><summary>handleCharacterMove — server/internal/world/movement.go</summary>

[Source definition](../../server/internal/world/movement.go#L148)

**Field operations in source order** — `packet.U16(p[3:])` → `packet.F32(p[5:])` → `packet.F32(p[9:])` → `packet.F32(p[13:])`.

```go
func (s *Session) handleCharacterMove(p []byte) {
	if s.dash != nil {
		return
	}
	if len(p) < 17 || s.char == nil {
		return
	}
	if s.player != nil && s.player.vehicleState().State == proto.VehiclePassenger {
		s.correctMovement("passenger cannot move independently")
		return
	}
	motion := p[2]
	direction, _ := packet.U16(p[3:])
	x, _ := packet.F32(p[5:])
	y, _ := packet.F32(p[9:])
	z, _ := packet.F32(p[13:])
	ch := s.char
	oldX, oldZ := ch.PosX, ch.PosZ
	if x != oldX || z != oldZ {
		s.pendingSkill = nil
	}
	if x != ch.PosX || z != ch.PosZ {
		s.cancelMove()
		s.cancelVehicleCast()
	}
	ok, reason := s.validatePlayerMovement(x, y, z, motion, direction, time.Now())
	if !ok {
		s.log.Printf("GX Server movement rejected: %s", reason)
		s.correctMovement(reason)
		return
	}
	if reason == heightRecovery {
		return
	}
	// GX also sends idle and jump-height snapshots. Horizontal movement can
	// interrupt preparation even with the jump flag set.
	moved := ch.PosX != oldX || ch.PosZ != oldZ
	if proto.CastInterruptingMotion(motion) || moved {
		s.cancelTravelCast()
		if s.cast != nil {
			s.log.Printf("GX Server World cast interrupted by locomotion skill_number=%d motion=0x%02X from=(%.3f,%.3f) to=(%.3f,%.3f)", s.cast.number, motion, oldX, oldZ, ch.PosX, ch.PosZ)
			s.cast = nil
			s.syncPlayerSpeed(false)
		}
	}
	if moved {
		s.movement.idleSince = time.Time{}
		s.autoAttack = false
		s.endMyShop() // moving cancels the personal market
	}
	x, y, z = ch.PosX, ch.PosY, ch.PosZ
	motion, direction = s.movement.motion, s.movement.direction
	if reason != "" {
		s.correctMovement(reason)
	}
	s.positionDirty = true
	if s.player != nil {
		s.player.UpdateCharacter(*ch)
		s.player.UpdateMotion(motion, direction)
	}
	s.partyMove()
	s.duelCheckMove()
	// A gated map (0x020A refusals) is left to the explicit portal request.
	if portal, ok := s.usablePortal(x, y, z, nil); ok && s.portalGate(portal.TargetMapID) == 0 {
		s.applyTeleport(s.destinationZone(portal.TargetMapID), portal.TargetX, portal.TargetY, portal.TargetZ, "portal teleport")
		return
	}
	// CZone::MoveUser: a cell change updates the view first, then the move
	// goes to the users that show this one.
	if s.player != nil && s.player.moveViewCell(x, z) {
		s.refreshView()
	}
	s.sendToViewers(buildCharacterMove(ch, motion, direction), "0x0501 character move (broadcast)")
	if time.Since(s.lastPositionSave) >= positionSaveInterval {
		s.savePosition()
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:215</summary>

[Source branch](../../server/internal/world/dispatch.go#L215)

```go
case packet.CharacterMove:
		s.handleCharacterMove(p)
```

</details>

<details><summary>Apply — internal/game/state.go:1311</summary>

[Source branch](../../internal/game/state.go#L1311)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:112</summary>

[Source branch](../../internal/game/state_entities_packets.go#L112)

```go
case proto.CharacterMove:
		m, err := proto.DecodeUserMove(p)
		if err != nil {
			return ev.packetError(err)
		}
		e := &s.Self
		if m.ID != s.SelfID {
			if e = s.Entities[m.ID]; e == nil {
				e = &Entity{Kind: KindUser, ID: m.ID}
				s.Entities[m.ID] = e
			}
		}
		e.Motion, e.Dir, e.X, e.Y, e.Z = m.Motion, m.Dir, m.X, m.Y, m.Z
		e.MoveSerial++
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:142</summary>

[Source branch](../../internal/app/combat_animation.go#L142)

```go
case proto.CharacterMove:
		if actor := a.playerActor(proto.NewReader(p).U32()); actor != nil {
			if move, err := proto.DecodeUserMove(p); err == nil && proto.CastInterruptingMotion(move.Motion) {
				actor.CancelCast()
			}
			if move, err := proto.DecodeUserMove(p); err == nil && move.Motion&0x3f != 0 {
				cancelGesture(actor)
			}
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:49</summary>

[Source branch](../../internal/app/skill_effects.go#L49)

```go
case proto.CharacterMove:
		if move, err := proto.DecodeUserMove(p); err == nil && proto.CastInterruptingMotion(move.Motion) {
			a.stopCastEffects(move.ID)
		}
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

<details><summary>confirmedPosition — internal/app/world_motion.go:337</summary>

[Source branch](../../internal/app/world_motion.go#L337)

```go
if proto.Op(p) == proto.CharacterMove {
			v.motion = a.state.Self.Motion
			v.moving = v.motion&0x3f != 0
			angle := float64(a.state.Self.Dir) / 65536 * 2 * math.Pi
			v.facing = render.V3{float32(math.Sin(angle)), 0, float32(math.Cos(angle))}
		}
```

</details>

## Opcode 0502

**`0x0502` — CharacterUserAutoAttack**

Requests auto-attacking a player and broadcasts the authoritative player attack outcome.

Declarations: [packet.CharacterUserAutoAttack](../../server/internal/packet/packet.go#L102), [proto.CharacterUserAutoAttack](../../internal/proto/opcodes.go#L85).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L22), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L260)

**S→C serializers:** [buildCharacterUserAttack (server/internal/world/pvp.go)](../../server/internal/world/pvp.go#L318)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1087), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L176), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L211)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterUserAttack — server/internal/world/pvp.go</summary>

[Source definition](../../server/internal/world/pvp.go#L318)

**Field operations in source order** — `w.U8(result)` → `w.U32(attackerID)` → `w.U32(targetID)` → `w.U16(damage)` → `w.U16(0)` → `w.U16(0)`.

```go
func buildCharacterUserAttack(attackerID, targetID uint32, result uint8, damage uint16) []byte {
	w := packet.New(packet.CharacterUserAutoAttack)
	w.U8(result)
	w.U32(attackerID)
	w.U32(targetID)
	w.U16(damage)
	w.U16(0)
	w.U16(0)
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

<details><summary>DecodeAttackResult — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L35)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeAttackResult(p []byte) (m AttackResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	return m, r.Err()
}
```

```go
type AttackResult struct {
	Result         uint8
	Source, Target uint32
	HP, SP, MP     uint16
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

<details><summary>dispatch — server/internal/world/dispatch.go:260</summary>

[Source branch](../../server/internal/world/dispatch.go#L260)

```go
case packet.CharacterUserAutoAttack:
		// PacketPC 0x0502: only a hostile user starts the attack.
		s.cancelMove()
		if len(p) >= 6 && s.char != nil && s.attackMovementAllowed() {
			id, _ := packet.U32(p[2:])
			if s.hostileUser(id) != nil {
				s.autoAttack, s.autoAttackTarget, s.autoAttackUser = true, id, true
				if !s.userAttackSwing(id) {
					s.autoAttack = false
				}
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:1087</summary>

[Source branch](../../internal/game/state.go#L1087)

```go
case proto.CharacterMobAutoAttack, proto.CharacterUserAutoAttack, proto.MobAttackCharacter:
		attack, err := proto.DecodeAttackResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastAttack = attack
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:176</summary>

[Source branch](../../internal/app/combat_animation.go#L176)

```go
case proto.CharacterMobAutoAttack, proto.CharacterUserAutoAttack:
		result := a.state.LastAttack
		if a.state.SelfID != 0 && result.Source == a.state.SelfID {
			a.markCombatAction()
			// Apply a swing already in flight after disengaging without
			// replacing the current pose or pausing ongoing movement.
			if (v.travel || v.moving) && v.approachTarget == 0 && !v.attackSent {
				a.deliverAttackResult(result, nil, "", "")
				return
			}
		}
		ranged := false
		if actor := a.playerActor(result.Source); actor != nil {
			if result.Result == 1 || rand.IntN(10) < 3 {
				a.playCharacterVoice(result.Source, voiceAttack)
			}
			typ := a.playerWeapon(result.Source)
			if result.Source == a.state.SelfID {
				a.confirmAttackStop()
				a.faceSkillTarget(result.Source, result.Target)
			}
			a.attackVariant++
			if !a.playFormAttack(result.Source, 0) && actor.PlayBasicAttack(typ, a.attackVariant) {
				ranged = a.startPhysicalProjectile(result, typ, actor)
				if ranged {
					// The string/shot cue follows the animation, not the missile's release,
					// so a replaced action or a fast attack speed cannot swallow it.
					a.wv.physicalProjectiles[len(a.wv.physicalProjectiles)-1].swingQueued = true
				}
				a.queueAttackSounds(result, typ, actor, ranged)
			}
		}
		if !ranged {
			a.deliverAttackResult(result, a.playerActor(result.Source), "", "")
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:211</summary>

[Source branch](../../internal/app/system_chat.go#L211)

```go
case proto.CharacterMobAutoAttack, proto.CharacterUserAutoAttack, proto.MobAttackCharacter:
		r := s.LastAttack
		target := a.chatEntityName(r.Target)
		message, style := 1000, uint8(0)
		if r.Source == s.SelfID {
			if r.Result == 1 {
				message = 1002
			}
			if r.Result == 3 {
				message = 1004
			}
		} else if r.Target == s.SelfID {
			message, style, target = 1001, 1, a.chatEntityName(r.Source)
			if r.Result == 1 {
				message = 1003
			}
			if r.Result == 3 {
				message = 1005
			}
		} else {
			return
		}
		a.combatMessage(style, message, map[string]string{"t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(r.HP))})
```

</details>

## Opcode 0503

**`0x0503` — CharacterMobAutoAttack**

Requests auto-attacking a mob and broadcasts the authoritative attack outcome.

Declarations: [packet.CharacterMobAutoAttack](../../server/internal/packet/packet.go#L103), [proto.CharacterMobAutoAttack](../../internal/proto/opcodes.go#L86).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L22), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L251)

**S→C serializers:** [buildCharacterMobAttack (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1465)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1087), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L176), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L211)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterMobAttack — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1465)

**Field operations in source order** — `w.U8(result)` → `w.U32(characterID)` → `w.U32(mobID)` → `w.U16(damage)` → `w.U16(0)` → `w.U16(0)`.

```go
func buildCharacterMobAttack(characterID, mobID uint32, result uint8, damage uint16) []byte {
	w := packet.New(packet.CharacterMobAutoAttack)
	w.U8(result)
	w.U32(characterID)
	w.U32(mobID)
	w.U16(damage)
	w.U16(0)
	w.U16(0)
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

<details><summary>DecodeAttackResult — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L35)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeAttackResult(p []byte) (m AttackResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	return m, r.Err()
}
```

```go
type AttackResult struct {
	Result         uint8
	Source, Target uint32
	HP, SP, MP     uint16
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

<details><summary>dispatch — server/internal/world/dispatch.go:251</summary>

[Source branch](../../server/internal/world/dispatch.go#L251)

```go
case packet.CharacterMobAutoAttack:
		s.cancelMove()
		if len(p) >= 6 && s.char != nil && s.attackMovementAllowed() {
			id, _ := packet.U32(p[2:])
			s.autoAttack, s.autoAttackTarget, s.autoAttackUser = true, id, false
			if !s.autoAttackSwing(id) {
				s.autoAttack = false
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:1087</summary>

[Source branch](../../internal/game/state.go#L1087)

```go
case proto.CharacterMobAutoAttack, proto.CharacterUserAutoAttack, proto.MobAttackCharacter:
		attack, err := proto.DecodeAttackResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastAttack = attack
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:176</summary>

[Source branch](../../internal/app/combat_animation.go#L176)

```go
case proto.CharacterMobAutoAttack, proto.CharacterUserAutoAttack:
		result := a.state.LastAttack
		if a.state.SelfID != 0 && result.Source == a.state.SelfID {
			a.markCombatAction()
			// Apply a swing already in flight after disengaging without
			// replacing the current pose or pausing ongoing movement.
			if (v.travel || v.moving) && v.approachTarget == 0 && !v.attackSent {
				a.deliverAttackResult(result, nil, "", "")
				return
			}
		}
		ranged := false
		if actor := a.playerActor(result.Source); actor != nil {
			if result.Result == 1 || rand.IntN(10) < 3 {
				a.playCharacterVoice(result.Source, voiceAttack)
			}
			typ := a.playerWeapon(result.Source)
			if result.Source == a.state.SelfID {
				a.confirmAttackStop()
				a.faceSkillTarget(result.Source, result.Target)
			}
			a.attackVariant++
			if !a.playFormAttack(result.Source, 0) && actor.PlayBasicAttack(typ, a.attackVariant) {
				ranged = a.startPhysicalProjectile(result, typ, actor)
				if ranged {
					// The string/shot cue follows the animation, not the missile's release,
					// so a replaced action or a fast attack speed cannot swallow it.
					a.wv.physicalProjectiles[len(a.wv.physicalProjectiles)-1].swingQueued = true
				}
				a.queueAttackSounds(result, typ, actor, ranged)
			}
		}
		if !ranged {
			a.deliverAttackResult(result, a.playerActor(result.Source), "", "")
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:211</summary>

[Source branch](../../internal/app/system_chat.go#L211)

```go
case proto.CharacterMobAutoAttack, proto.CharacterUserAutoAttack, proto.MobAttackCharacter:
		r := s.LastAttack
		target := a.chatEntityName(r.Target)
		message, style := 1000, uint8(0)
		if r.Source == s.SelfID {
			if r.Result == 1 {
				message = 1002
			}
			if r.Result == 3 {
				message = 1004
			}
		} else if r.Target == s.SelfID {
			message, style, target = 1001, 1, a.chatEntityName(r.Source)
			if r.Result == 1 {
				message = 1003
			}
			if r.Result == 3 {
				message = 1005
			}
		} else {
			return
		}
		a.combatMessage(style, message, map[string]string{"t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(r.HP))})
```

</details>

## Opcode 0504

**`0x0504` — CharacterDeath**

Announces character death to clients.

Declarations: [packet.CharacterDeath](../../server/internal/packet/packet.go#L104), [proto.CharacterDeath](../../internal/proto/opcodes.go#L87).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterDeath (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1487)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1093), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L154), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L211), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L53), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L334)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterDeath — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1487)

**Field operations in source order** — `w.U32(characterID)` → `w.U8(deathType)` → `w.U32(killerID)`.

```go
func buildCharacterDeath(characterID uint32, deathType uint8, killerID uint32) []byte {
	w := packet.New(packet.CharacterDeath)
	w.U32(characterID)
	w.U8(deathType)
	w.U32(killerID)
	return w.MustFinish()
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

<details><summary>Apply — internal/game/state.go:1093</summary>

[Source branch](../../internal/game/state.go#L1093)

```go
case proto.MobDeath, proto.CharacterDeath:
		r := proto.NewReader(p)
		id := r.U32()
		deathType := r.U8()
		killer := r.U32()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		if id == s.SelfID && op == proto.CharacterDeath {
			if !s.Self.Dead {
				s.DeathLossFree = deathType == 2 && killer == 0 || deathType == 1 && (s.Duel.Outcome == 2 || s.GuildDuel.deathLeavePending)
				s.GuildDuel.deathLeavePending = false
			}
			s.Self.Dead = true
			s.Oxygen = proto.OxygenStatus{}
			s.Pools.HP = 0
		}
		if e := s.Entities[id]; e != nil {
			e.Dead = true
			e.HP = 0
			e.HealthKnown = true
		}
		if s.Target == id {
			s.Target = 0
		}
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:154</summary>

[Source branch](../../internal/app/audio.go#L154)

```go
case proto.CharacterDeath:
		a.playCharacterVoice(proto.NewReader(p).U32(), voiceDeath)
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:211</summary>

[Source branch](../../internal/app/combat_animation.go#L211)

```go
case proto.CharacterDeath:
		id := proto.NewReader(p).U32()
		if c := a.playerActor(id); c != nil {
			c.PlayAction(9, true)
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:53</summary>

[Source branch](../../internal/app/skill_effects.go#L53)

```go
case proto.CharacterDeath:
		a.stopCastEffects(proto.NewReader(p).U32())
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:334</summary>

[Source branch](../../internal/app/system_chat.go#L334)

```go
case proto.CharacterDeath:
		r := proto.NewReader(p)
		id := r.U32()
		if id == s.SelfID {
			a.systemMessage(2, 1, nil)
		}
```

</details>

## Opcode 0505

**`0x0505` — CharacterReviveHitpoints**

Synchronizes the character's resource values after revival.

Declarations: [packet.CharacterReviveHitpoints](../../server/internal/packet/packet.go#L101), [proto.CharacterReviveHitpoints](../../internal/proto/opcodes.go#L84).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterReviveHitpoints (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1522)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1061)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterReviveHitpoints — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1522)

**Field operations in source order** — `w.U32(characterID)` → `w.U32(hp)` → `w.U32(mp)` → `w.U32(sp)`.

```go
func buildCharacterReviveHitpoints(characterID, hp, mp, sp uint32) []byte {
	w := packet.New(packet.CharacterReviveHitpoints)
	w.U32(characterID)
	w.U32(hp)
	w.U32(mp)
	w.U32(sp)
	return w.MustFinish()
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

<details><summary>Apply — internal/game/state.go:1061</summary>

[Source branch](../../internal/game/state.go#L1061)

```go
case proto.CharacterReviveHitpoints:
		r := proto.NewReader(p)
		id := r.U32()
		hp, mp, sp := r.U32(), r.U32(), r.U32()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		if id == s.SelfID {
			s.Pools = proto.Pools{HP: hp, MP: mp, SP: sp}
		}
```

</details>

## Opcode 0506

**`0x0506` — CharacterMotion**

Requests or broadcasts character motion state for animation.

Declarations: [packet.CharacterMotion](../../server/internal/packet/packet.go#L105), [proto.CharacterMotion](../../internal/proto/opcodes.go#L88).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L22), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L217)

**S→C serializers:** [buildCharacterMotion (server/internal/world/character.go)](../../server/internal/world/character.go#L534)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L299), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L55)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterMotion — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L534)

**Field operations in source order** — `w.U32(characterID)` → `w.U8(motion)`.

```go
func buildCharacterMotion(characterID uint32, motion uint8) []byte {
	w := packet.New(packet.CharacterMotion)
	w.U32(characterID)
	w.U8(motion)
	return w.MustFinish()
}
```

</details>

<details><summary>MotionPacket — internal/proto/motion.go</summary>

[Source definition](../../internal/proto/motion.go#L37)

**Field operations in source order** — `w.U8(motion)`.

```go
func MotionPacket(motion uint8) []byte {
	w := NewWriter(CharacterMotion)
	w.U8(motion)
	return w.Bytes()
}
```

</details>

<details><summary>IsIdleVariation — internal/proto/motion.go</summary>

[Source definition](../../internal/proto/motion.go#L28)

```go
func IsIdleVariation(motion uint8) bool {
	return motion == MotionIdle1 || motion == MotionIdle2
}
```

</details>

<details><summary>DecodeCharacterMotion — internal/proto/motion.go</summary>

[Source definition](../../internal/proto/motion.go#L43)

**Field operations in source order** — `r.U32()` → `r.U8()`.

```go
func DecodeCharacterMotion(p []byte) (CharacterMotionResult, error) {
	r := NewReader(p)
	m := CharacterMotionResult{ID: r.U32(), Motion: r.U8()}
	if r.Err() != nil {
		return CharacterMotionResult{}, r.Err()
	}
	if r.Remaining() != 0 {
		return CharacterMotionResult{}, fmt.Errorf("motion: trailing bytes")
	}
	return m, nil
}
```

```go
type CharacterMotionResult struct {
	ID     uint32
	Motion uint8
}
```

</details>

<details><summary>GestureAction — internal/proto/motion.go</summary>

[Source definition](../../internal/proto/motion.go#L18)

```go
func GestureAction(motion uint8) (int, bool) {
	if motion < 116 || motion > 125 {
		return 0, false
	}
	if motion >= 124 {
		return int(motion), true
	}
	return int(motion ^ 1), true
}
```

</details>

<details><summary>handleMotion — server/internal/world/session.go</summary>

[Source definition](../../server/internal/world/session.go#L1056)

```go
func (s *Session) handleMotion(p []byte) {
	if len(p) < 3 || s.char == nil {
		return
	}
	motion := p[2]
	if proto.IsIdleVariation(motion) {
		return // idle variations are selected by World
	}
	s.movement.idleSince = time.Time{}
	if motion == 2 && s.player != nil && s.player.vehicleState().State == proto.VehiclePassenger {
		s.dismount()
		return
	}
	if s.ridingVehicle() && motion != proto.MotionJump {
		return
	}
	s.cancelVehicleCast()
	if motion == proto.MotionJump {
		// A swing or cast has just been committed: no jump for that instant.
		if time.Now().Before(s.attackMoveUntil) {
			return
		}
		if !s.startMovementJump(time.Now()) {
			return
		}
		s.autoAttack, s.pendingSkill = false, nil
		if s.cast != nil {
			s.cast = nil
			s.syncPlayerSpeed(false)
		}
	}
	if s.player != nil {
		switch motion {
		case MotionSitDown:
			s.player.SetSitting(true)
		case MotionStandUp:
			s.player.SetSitting(false)
		}
		if motion != MotionSitDown {
			s.endMyShop() // standing, jumping or any other motion ends the market
		}
	}
	s.broadcastNear(buildCharacterMotion(s.char.ID, motion), "0x0506 character motion", true)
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

<details><summary>dispatch — server/internal/world/dispatch.go:217</summary>

[Source branch](../../server/internal/world/dispatch.go#L217)

```go
case packet.CharacterMotion:
		s.handleMotion(p)
```

</details>

<details><summary>Apply — internal/game/state.go:299</summary>

[Source branch](../../internal/game/state.go#L299)

```go
case proto.CharacterMotion:
		m, err := proto.DecodeCharacterMotion(p)
		if err != nil {
			return fail(err)
		}
		s.LastMotion = m
		e := &s.Self
		if m.ID != s.SelfID {
			e = s.Entities[m.ID]
			if e == nil {
				e = &Entity{Kind: KindUser, ID: m.ID}
				s.Entities[m.ID] = e
			}
		}
		if m.Motion == proto.MotionSitDown {
			e.Sitting = true
		} else if m.Motion == proto.MotionStandUp {
			e.Sitting = false
		} else if _, ok := proto.GestureAction(m.Motion); ok || proto.IsIdleVariation(m.Motion) || m.Motion == proto.MotionJump || m.Motion == proto.MotionBackstep || m.Motion == proto.MotionEvadeLeft || m.Motion == proto.MotionEvadeRight {
			e.Gesture, e.GestureSerial = m.Motion, e.GestureSerial+1
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:55</summary>

[Source branch](../../internal/app/combat_animation.go#L55)

```go
case proto.CharacterMotion:
		m := a.state.LastMotion
		if m.ID == a.state.SelfID && (m.Motion == proto.MotionSitDown || m.Motion == proto.MotionStandUp) {
			v.sitPending = false
		}
		if m.Motion == proto.MotionSitDown || m.Motion == proto.MotionStandUp {
			if actor := a.playerActor(m.ID); actor != nil && !actor.PlayingAction(8) {
				action := 10
				if m.Motion == proto.MotionStandUp {
					action = 11
				}
				actor.PlayAction(action, false)
			}
		}
```

</details>

## Opcode 0507

**`0x0507` — CharacterEquipment**

Updates the appearance of equipped slots after an equipment change.

Declarations: [packet.CharacterEquipment](../../server/internal/packet/packet.go#L106), [proto.CharacterEquipment](../../internal/proto/opcodes.go#L89).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterEquipment (server/internal/world/character.go)](../../server/internal/world/character.go#L563)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1311), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L79)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterEquipment — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L563)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U8(slot)` → `w.U8(it.Type)` → `w.U8(it.TypeID)` → `w.U8(enchantLevel(it))` → `w.Bytes(it.Gems[:])` → `w.Bytes(make([]byte, 6))` → `w.Bytes(make([]byte, 9))`.

```go
func buildCharacterEquipment(ch *db.Character, items []db.Item, slot uint8) []byte {
	w := packet.New(packet.CharacterEquipment)
	w.U32(ch.ID)
	w.U8(slot)
	it := equippedItem(items, slot)
	if it != nil {
		w.U8(it.Type)
		w.U8(it.TypeID)
		w.U8(enchantLevel(it))
		// The client always reads 6 more bytes (0x0058f980): the cloak
		// badge, zero for other slots.
		if slot == 7 {
			w.Bytes(it.Gems[:])
		} else {
			w.Bytes(make([]byte, 6))
		}
	} else {
		w.Bytes(make([]byte, 9))
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeEquipment — internal/proto/entities.go</summary>

[Source definition](../../internal/proto/entities.go#L79)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()`.

```go
func DecodeEquipment(p []byte) (m EquipmentChange, err error) {
	r := NewReader(p)
	m.ID = r.U32()
	m.Slot, m.Type, m.TypeID, m.Enchant = r.U8(), r.U8(), r.U8(), r.U8()
	for i := range m.Cloak {
		m.Cloak[i] = r.U8()
	}
	return m, r.Err()
}
```

```go
type EquipmentChange struct {
	ID                          uint32
	Slot, Type, TypeID, Enchant uint8
	Cloak                       [6]uint8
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

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:79</summary>

[Source branch](../../internal/game/state_entities_packets.go#L79)

```go
case proto.CharacterEquipment:
		m, err := proto.DecodeEquipment(p)
		if err != nil {
			return ev.packetError(err)
		}
		e := s.Entities[m.ID]
		if m.ID == s.SelfID {
			e = &s.Self
		}
		if e != nil && e.Shape != nil && m.Slot < 8 {
			copyShape := *e.Shape
			copyShape.Equipment[m.Slot] = [3]uint8{m.Type, m.TypeID, m.Enchant}
			if m.Slot == 7 {
				copyShape.Cloak = m.Cloak
			}
			e.Shape = &copyShape
		}
```

</details>

## Opcode 0508

**`0x0508` — LevelUpSelf**

Updates the local character after a level increase.

Declarations: [packet.LevelUpSelf](../../server/internal/packet/packet.go#L79), [proto.LevelUpSelf](../../internal/proto/opcodes.go#L63).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildLevelUp (server/internal/world/combat.go)](../../server/internal/world/combat.go#L642)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L980), [confirmedPlayerFeedback (internal/app/player_feedback.go)](../../internal/app/player_feedback.go#L41), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L173), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L101)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildLevelUp — server/internal/world/combat.go</summary>

[Source definition](../../server/internal/world/combat.go#L642)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U16(ch.Level)` → `w.U16(ch.StatPoint)` → `w.U16(ch.SkillPoint)` → `w.U32(prev)` → `w.U32(next)`.

```go
func buildLevelUp(op packet.Opcode, ch *db.Character) []byte {
	prev, next := expBounds(ch)
	w := packet.New(op)
	w.U32(ch.ID)
	w.U16(ch.Level)
	w.U16(ch.StatPoint)
	w.U16(ch.SkillPoint)
	w.U32(prev)
	w.U32(next)
	return w.MustFinish()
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

<details><summary>Apply — internal/game/state.go:980</summary>

[Source branch](../../internal/game/state.go#L980)

```go
case proto.LevelUpSelf, proto.LevelUpOther:
		r := proto.NewReader(p)
		id, level, stats, skills := r.U32(), r.U16(), r.U16(), r.U16()
		prev, next := r.U32(), r.U32()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		for i, c := range s.Slots {
			if c.ID == id {
				// Native/Rapture levelUp grants +1 to the job's primary
				// attribute per level; it is not an allocated stat point.
				if level > c.Level && c.Class < 6 {
					var d proto.StatPoints
					d[[...]int{0, 2, 1, 5, 3, 4}[c.Class]] = level - c.Level
					addAttributes(&c, d)
				}
				c.Level = level
				s.Slots[i] = c
			}
		}
		if id == s.SelfID {
			s.Details.StatPoint, s.Details.SkillPoint = stats, skills
			s.Details.PrevExp, s.Details.NextExp = prev, next
		}
```

</details>

<details><summary>confirmedPlayerFeedback — internal/app/player_feedback.go:41</summary>

[Source branch](../../internal/app/player_feedback.go#L41)

```go
case proto.LevelUpSelf, proto.LevelUpOther:
		r := proto.NewReader(p)
		id, level := r.U32(), r.U16()
		// GM point updates reuse 0508 without increasing the level.
		if id != a.state.SelfID || level > previousLevel {
			a.queuePlayerFeedback(id, proto.PlayerLevelFeedback)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:173</summary>

[Source branch](../../internal/app/system_chat.go#L173)

```go
case proto.LevelUpSelf, proto.LevelUpOther:
		r := proto.NewReader(p)
		id, level := r.U32(), r.U16()
		message := 218
		if id == s.SelfID {
			message = 217
		}
		a.systemMessage(3, message, map[string]string{"p": a.chatEntityName(id), "v": number(uint32(level))})
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:101</summary>

[Source branch](../../internal/app/world_packets.go#L101)

```go
if proto.Op(p) == proto.LevelUpSelf {
		if ch, ok := a.selfSlot(); ok {
			previousLevel = ch.Level
		}
	}
```

</details>

## Opcode 050a

**`0x050A` — UseItem**

Requests use of an item in inventory and reports the result.

Declarations: [packet.UseItem](../../server/internal/packet/packet.go#L122), [proto.UseItem](../../internal/proto/opcodes.go#L105).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L22), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L85)

**S→C serializers:** [buildUseItemResult (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L114)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L744), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L102), [confirmedItems (internal/app/item_cooldowns.go)](../../internal/app/item_cooldowns.go#L65), [dispatchShortcut (internal/app/revolver.go)](../../internal/app/revolver.go#L482), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L193), [applyInventoryFeedback (internal/app/world_packets.go)](../../internal/app/world_packets.go#L300)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildUseItemResult — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L114)

**Field operations in source order** — `w.U32(characterID)` → `w.Bytes(make([]byte, 4))` → `w.Count(0)` → `w.Bytes([]byte{it.Bag, it.Slot, it.Type, it.TypeID})` → `w.Count(it.Count)`.

```go
func buildUseItemResult(characterID uint32, it *db.Item) []byte {
	w := packet.New(packet.UseItem)
	w.U32(characterID)
	if it == nil {
		w.Bytes(make([]byte, 4))
		w.Count(0)
	} else {
		w.Bytes([]byte{it.Bag, it.Slot, it.Type, it.TypeID})
		w.Count(it.Count)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>UseItemPacket — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L96)

**Field operations in source order** — `w.U8(bag)` → `w.U8(slot)`.

```go
func UseItemPacket(bag, slot uint8) []byte {
	w := NewWriter(UseItem)
	w.U8(bag)
	w.U8(slot)
	return w.Bytes()
}
```

</details>

<details><summary>TargetResurrectionItemPacket — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L104)

**Field operations in source order** — `w.U8(bag)` → `w.U8(slot)` → `w.U32(target)`.

```go
func TargetResurrectionItemPacket(bag, slot uint8, target uint32) []byte {
	w := NewWriter(UseItem)
	w.U8(bag)
	w.U8(slot)
	w.U32(target)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeItemUse — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L118)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()`.

```go
func DecodeItemUse(p []byte) (m ItemUseResult, err error) {
	r := NewReader(p)
	m.ID = r.U32()
	m.Bag, m.Slot, m.Type, m.TypeID, m.Count = r.U8(), r.U8(), r.U8(), r.U8(), r.Count()
	return m, r.Err()
}
```

```go
type ItemUseResult struct {
	ID                      uint32
	Bag, Slot, Type, TypeID uint8
	Count                   uint16
}
```

</details>

<details><summary>handleUseItem — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L261)

**Field operations in source order** — `packet.U32(p[4:])`.

```go
func (s *Session) handleUseItem(p []byte) {
	if len(p) < 4 || s.char == nil {
		return
	}
	ch := s.char
	bag, slot := p[2], p[3]
	if !isValidItemPosition(bag, slot) {
		return
	}
	reject := func(why string) {
		s.log.Printf("GX Server World rejected use item bag=%d slot=%d: %s", bag, slot, why)
		s.send(buildUseItemResult(ch.ID, nil), "0x050A use item rejected")
	}
	i := findItem(s.items, bag, slot)
	if i < 0 || s.items[i].Count == 0 {
		reject("empty slot")
		return
	}
	it := s.items[i]
	def := db.MustDefs().Item(it.Type, it.TypeID)
	if def == nil {
		reject("no item definition")
		return
	}
	if isQuestItemType(it.Type) {
		if !s.useQuestItem(i) {
			reject("cannot use quest item")
		}
		return
	}
	if !isConsumableType(it.Type) {
		reject("not a consumable")
		return
	}
	if def.Range == 0 || def.AttackTime == 0 {
		if states, _, allDebuffs := statusItemRule(def.Special); states != 0 || allDebuffs {
			if !s.useStatusItem(i, def) {
				reject("status item unavailable")
			}
			return
		}
	}
	switch def.Special {
	case specialFirecracker:
		if !s.useFirecracker(i, def) {
			reject("firecracker unavailable")
		}
		return
	case specialSkillReset:
		if !s.resetSkillsWithItem(i) {
			reject("skill reset unavailable")
		}
		return
	case specialTargetResurrection:
		var target uint32
		if len(p) == 8 {
			target, _ = packet.U32(p[4:])
		}
		if !s.resurrectWithItem(i, target) {
			reject("invalid resurrection target")
		}
		return
	case specialItemBox:
		if !s.openItemBox(i, def.ReqVg) {
			reject("item box unavailable or insufficient inventory space")
		}
		return
	case specialPartySummon:
		s.beginPartySummon(i, def)
		return
	case specialTeleportStone:
		s.openTeleportStone(it)
		return
	case specialTeleportRune:
		s.beginTeleportRune(i, def)
		return
	case specialMovementRune:
		s.beginMovementRune(i, def)
		return
	case specialChangeName:
		if ch.RenamePending {
			reject("rename already pending")
			return
		}
		if err := db.EnableRename(ch.ID); err != nil {
			s.log.Printf("GX Server World failed to enable rename: %v", err)
			return
		}
		ch.RenamePending = true
		res, err := s.consumeOne(i)
		if err != nil {
			s.log.Printf("GX Server World failed to consume item: %v", err)
		}
		s.log.Printf("GX Server World name-change stone used character_id=%d", ch.ID)
		s.send(buildUseItemResult(ch.ID, &res), "0x050A use item")
		return
	case specialResetStats:
		var res db.Item
		if !s.inventoryOperation(func() {
			if !resetStats(s.char) {
				s.operation.err = fmt.Errorf("class progression is unavailable")
				return
			}
			res, s.operation.err = s.consumeOne(i)
		}) {
			reject("stat reset could not be saved")
			return
		}
		stats := s.stats()
		s.log.Printf("GX Server World reset stats character_id=%d stat_point=%d", ch.ID, ch.StatPoint)
		s.send(buildUseItemResult(ch.ID, &res), "0x050A use item")
		s.send(buildStatsReset(ch.StatPoint, ch.Str, ch.Rec, ch.Int, ch.Wis, ch.Dex, ch.Luc), "0x0214 stats reset")
		s.send(buildMaxEnergy(ch, 0, stats.MaxHP), "0x050B max hp (reset)")
		s.send(buildMaxEnergy(ch, 1, stats.MaxSP), "0x050B max sp (reset)")
		s.send(buildMaxEnergy(ch, 2, stats.MaxMP), "0x050B max mp (reset)")
		s.send(buildAdditionalStats(&stats), "0x0526 additional stats after stat reset")
		s.send(buildCurrentHitpoints(&stats), "0x0521 current hp/mp/sp (reset)")
		return
	}
	// CUser::ItemUse -> UseItemSkill: Range/AttackTime name a skill
	// (candies, remedies, charms) that the item casts on its user.
	{
		if sk := itemBuffSkill(def); sk != nil {
			if def.Special == 50 && !s.canUseExpReset() {
				reject("EXP wheel requires arena map and half-level EXP")
				return
			}
			if s.dead || ch.CurrentHP == 0 || s.cast != nil || s.dash != nil || s.actionBlocked() || s.ridingVehicle() {
				reject("cannot cast item skill in current state")
				return
			}
			if !s.canAddEffect(sk, ch.ID) {
				reject("stronger buff already active")
				return
			}
			cd := cooldownForReqIg(def.ReqIg)
			if last, ok := s.itemCooldowns[def.ReqIg]; ok && cd > 0 && time.Since(last) < cd {
				reject("cooldown")
				return
			}
			res, err := s.consumeOne(i)
			if err != nil {
				s.log.Printf("GX Server World failed to consume item: %v", err)
				return
			}
			if cd > 0 {
				s.itemCooldowns[def.ReqIg] = time.Now()
			}
			s.persist()
			s.send(buildUseItemResult(ch.ID, &res), "0x050A use item")
			s.send(buildRemoveItem(&res, res.Count == 0), "0x0206 remove item")
			if _, ok := s.addEffect(sk, 0, ch.ID); ok {
				s.announceItemSkill(sk)
				if def.Special == 50 {
					s.char.Exp, _ = expBounds(s.char)
					s.persist()
					st := s.stats()
					s.send(buildCharacterDetails(s.char, &st), "EXP wheel authoritative details")
				}
				s.log.Printf("GX Server World item skill item=%d/%d skill_id=%d level=%d keep=%d", def.Type, def.TypeID, sk.SkillID, sk.SkillLevel, sk.KeepSeconds)
			}
			return
		}
	}
	hp, mp, sp := pos16(def.ConstHP), pos16(def.ConstMP), pos16(def.ConstSP)
	if (def.Special != specialNone && def.Special != specialPercentHealingPotion) || hp+mp+sp == 0 {
		reject(fmt.Sprintf("unsupported special=%d", def.Special))
		return
	}
	cd := cooldownForReqIg(def.ReqIg)
	if last, ok := s.itemCooldowns[def.ReqIg]; ok && cd > 0 && time.Since(last) < cd {
		reject("cooldown")
		return
	}
	res, err := s.consumeOne(i)
	if err != nil {
		s.log.Printf("GX Server World failed to consume item: %v", err)
		return
	}
	before := s.stats()
	s.healDelta(recoveryAmount(hp, before.MaxHP, def.Special), recoveryAmount(mp, before.MaxMP, def.Special),
		recoveryAmount(sp, before.MaxSP, def.Special))
	if cd > 0 {
		s.itemCooldowns[def.ReqIg] = time.Now()
	}
	s.persist()
	after := s.stats()
	s.log.Printf("GX Server World used consumable %d/%d remaining=%d hp=%d mp=%d sp=%d", res.Type, res.TypeID, res.Count, after.CurrentHP, after.CurrentMP, after.CurrentSP)
	s.send(buildUseItemResult(ch.ID, &res), "0x050A use item")
	s.send(buildRemoveItem(&res, res.Count == 0), "0x0206 remove item")
	s.send(buildCurrentHitpoints(&after), "0x0521 current hp/mp/sp")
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

<details><summary>dispatch — server/internal/world/dispatch.go:85</summary>

[Source branch](../../server/internal/world/dispatch.go#L85)

```go
case packet.UseItem:
		s.handleUseItem(p)
```

</details>

<details><summary>Apply — internal/game/state.go:744</summary>

[Source branch](../../internal/game/state.go#L744)

```go
case proto.UseItem:
		result, err := proto.DecodeItemUse(p)
		if err != nil {
			return fail(err)
		}
		if result.ID == s.SelfID {
			s.LastItemUse = result
			if result.Type != 0 {
				it := s.Inventory[[2]uint8{result.Bag, result.Slot}]
				it.Bag, it.Slot, it.Type, it.TypeID, it.Count = result.Bag, result.Slot, result.Type, result.TypeID, result.Count
				s.applyItem(it)
			}
		}
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:102</summary>

[Source branch](../../internal/app/audio.go#L102)

```go
case proto.UseItem:
		r := a.state.LastItemUse
		if r.Bag != 0 {
			if pos, ok := a.effectPosition(r.ID); ok {
				distance := pos.Sub(a.wv.pos).Len()
				if distance < 10 {
					name := a.audioPath("ch_potion01.wav", false)
					a.audioError(name, a.sound.Play(name, float64(1-distance/10)))
				}
			}
		} else if r.ID == a.state.SelfID {
			name := a.audioPath("ui_error001.wav", false)
			a.audioError(name, a.sound.Play(name, 1))
		}
```

</details>

<details><summary>confirmedItems — internal/app/item_cooldowns.go:65</summary>

[Source branch](../../internal/app/item_cooldowns.go#L65)

```go
if op == proto.UseItem {
		it := a.state.LastItemUse
		if it.ID != a.state.SelfID || it.Type == 0 {
			return
		}
		if d := a.itemsItem(it.Type, it.TypeID); d != nil {
			if d.Range != 0 && d.AttackTime != 0 {
				a.loadSkills()
				if sk, ok := a.skillDefs[sdata.SkillKey{ID: d.Range, Level: d.AttackTime}]; ok && sk.Effect == 4 {
					a.markCombatAction()
					if a.wv != nil {
						a.confirmSkillStop(0)
					}
				}
			}
			if seconds := itemReuseSeconds(d.ReqIg); seconds > 0 {
				if v.cooldowns == nil {
					v.cooldowns = map[uint8]float64{}
				}
				v.cooldowns[d.ReqIg] = a.clock + seconds
			}
			if (d.Special == 0 || d.Special == 17) && (d.RecoveryHP > 0 || d.RecoveryMP > 0 || d.RecoverySP > 0) {
				v.restoration = &potionRestoration{d.Name, a.state.Pools, [3]bool{d.RecoveryHP > 0, d.RecoveryMP > 0, d.RecoverySP > 0}, a.clock + 2}
			}
		}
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

<details><summary>confirmedSystemChat — internal/app/system_chat.go:193</summary>

[Source branch](../../internal/app/system_chat.go#L193)

```go
case proto.UseItem:
		it := s.LastItemUse
		if it.ID == s.SelfID {
			if a.arc != nil {
				if d := a.itemsItem(it.Type, it.TypeID); d != nil && (d.RecoveryHP > 0 || d.RecoveryMP > 0 || d.RecoverySP > 0) {
					return
				}
			}
			if name := itemName(it.Type, it.TypeID); name != "" {
				a.systemMessage(3, 111, map[string]string{"i": name})
			}
		}
```

</details>

<details><summary>applyInventoryFeedback — internal/app/world_packets.go:300</summary>

[Source branch](../../internal/app/world_packets.go#L300)

```go
if op == proto.UseItem && proto.NewReader(p).U32() == a.state.SelfID {
		a.inventory.pending = false
		if !a.compose.pending {
			a.inventory.message = a.tr(12275)
			if a.state.LastItemUse.Type == 0 {
				a.inventory.message = a.tr(12276)
			}
		}
	}
```

</details>

## Opcode 050b

**`0x050B` — CharacterMaxEnergy**

Updates the client's energy limits.

Declarations: [packet.CharacterMaxEnergy](../../server/internal/packet/packet.go#L123), [proto.CharacterMaxEnergy](../../internal/proto/opcodes.go#L106).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMaxEnergy (server/internal/world/character.go)](../../server/internal/world/character.go#L474)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L715)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMaxEnergy — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L474)

**Field operations in source order** — `w.U32(charID(ch))` → `w.U8(hitpointType)` → `w.U32(value)`.

```go
func buildMaxEnergy(ch *db.Character, hitpointType uint8, value uint32) []byte {
	w := packet.New(packet.CharacterMaxEnergy)
	w.U32(charID(ch))
	w.U8(hitpointType)
	w.U32(value)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeMaxEnergy — internal/proto/stats.go</summary>

[Source definition](../../internal/proto/stats.go#L71)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U32()`.

```go
func DecodeMaxEnergy(p []byte) (s MaxEnergy, err error) {
	r := NewReader(p)
	s.ID, s.Kind, s.Value = r.U32(), r.U8(), r.U32()
	return s, r.Err()
}
```

```go
type MaxEnergy struct {
	ID    uint32
	Kind  uint8
	Value uint32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:715</summary>

[Source branch](../../internal/game/state.go#L715)

```go
case proto.CharacterMaxEnergy:
		m, err := proto.DecodeMaxEnergy(p)
		if err != nil {
			return fail(err)
		}
		if m.ID == s.SelfID {
			switch m.Kind {
			case 0:
				s.Details.MaxHP = m.Value
			case 1:
				s.Details.MaxSP = m.Value
			case 2:
				s.Details.MaxMP = m.Value
			}
		}
```

</details>

## Opcode 050c

**`0x050C` — SkillUsedSpMp**

Updates the SP and MP values affected by skill use.

Declarations: [packet.SkillUsedSpMp](../../server/internal/packet/packet.go#L124), [proto.SkillUsedSpMp](../../internal/proto/opcodes.go#L107).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildSkillUsedSpMp (server/internal/world/skillcast.go)](../../server/internal/world/skillcast.go#L134)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L966)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSkillUsedSpMp — server/internal/world/skillcast.go</summary>

[Source definition](../../server/internal/world/skillcast.go#L134)

**Field operations in source order** — `w.U32(sp)` → `w.U32(mp)`.

```go
func buildSkillUsedSpMp(sp, mp uint32) []byte {
	w := packet.New(packet.SkillUsedSpMp)
	w.U32(sp)
	w.U32(mp)
	return w.MustFinish()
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

<details><summary>Apply — internal/game/state.go:966</summary>

[Source branch](../../internal/game/state.go#L966)

```go
case proto.SkillUsedSpMp:
		r := proto.NewReader(p)
		sp, mp := r.U32(), r.U32()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		s.Pools.SP -= min(s.Pools.SP, sp)
		s.Pools.MP -= min(s.Pools.MP, mp)
```

</details>

## Opcode 050d

**`0x050D` — BuffAdd**

Adds a buff to the receiving client's character state.

Declarations: [packet.BuffAdd](../../server/internal/packet/packet.go#L126), [proto.BuffAdd](../../internal/proto/opcodes.go#L109).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildBuffAdd (server/internal/world/playereffects.go)](../../server/internal/world/playereffects.go#L117)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L673), [confirmedBuffs (internal/app/buffs.go)](../../internal/app/buffs.go#L44), [confirmedBuffs (internal/app/buffs.go)](../../internal/app/buffs.go#L55)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildBuffAdd — server/internal/world/playereffects.go</summary>

[Source definition](../../server/internal/world/playereffects.go#L117)

**Field operations in source order** — `w.U32(id)` → `w.U16(skillID)` → `w.U8(level)`.

```go
func buildBuffAdd(id uint32, skillID uint16, level uint8) []byte {
	w := packet.New(packet.BuffAdd)
	w.U32(id)
	w.U16(skillID)
	w.U8(level)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeBuffAdd — internal/proto/buffs.go</summary>

[Source definition](../../internal/proto/buffs.go#L27)

**Field operations in source order** — `r.U32()` → `r.U16()` → `r.U8()`.

```go
func DecodeBuffAdd(p []byte) (b ActiveBuff, err error) {
	r := NewReader(p)
	b.Instance, b.Skill, b.Level = r.U32(), r.U16(), r.U8()
	return b, r.Err()
}
```

```go
type ActiveBuff struct {
	Instance     uint32
	Skill        uint16
	Level        uint8
	Remaining    uint32
	HasRemaining bool
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:673</summary>

[Source branch](../../internal/game/state.go#L673)

```go
case proto.BuffAdd:
		b, err := proto.DecodeBuffAdd(p)
		if err != nil {
			return fail(err)
		}
		if err := s.addBuff(b); err != nil {
			return fail(err)
		}
		s.LastBuff = b
```

</details>

<details><summary>confirmedBuffs — internal/app/buffs.go:44</summary>

[Source branch](../../internal/app/buffs.go#L44)

```go
if !exists || op == proto.CharacterActiveBuffs || op == proto.BuffAdd && b.Instance == a.state.LastBuff.Instance {
			def, _ := a.skillDefinition(b.Skill, b.Level)
			seconds := def.KeepSeconds()
			if b.HasRemaining {
				seconds = b.Remaining
			}
			badge = buffBadge{buff: b, def: def, until: a.clock + float64(seconds), timed: b.HasRemaining || seconds > 0, duration: max(seconds, def.KeepSeconds())}
		}
```

</details>

<details><summary>confirmedBuffs — internal/app/buffs.go:55</summary>

[Source branch](../../internal/app/buffs.go#L55)

```go
if op == proto.BuffAdd && a.state.LastBuff.Skill == warehouseCallSkill {
		a.openRemoteWarehouse() // using the rune opens the warehouse at once
	}
```

</details>

## Opcode 050e

**`0x050E` — BuffRemove**

Removes a buff from the receiving client's character state.

Declarations: [packet.BuffRemove](../../server/internal/packet/packet.go#L127), [proto.BuffRemove](../../internal/proto/opcodes.go#L110).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [removeEffectsInternal (server/internal/world/playereffects.go)](../../server/internal/world/playereffects.go#L223), [clearBuffsOnDeath (server/internal/world/skillattack.go)](../../server/internal/world/skillattack.go#L311)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L682)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>removeEffectsInternal — server/internal/world/playereffects.go</summary>

[Source definition](../../server/internal/world/playereffects.go#L223)

**Field operations in source order** — `w.U32(b.ID)`.

```go
func (s *Session) removeEffectsInternal(match func(*ActiveBuff) bool, why string, includeMapCurses bool) {
	before := s.speeds()
	kept := s.buffs[:0]
	var removed []ActiveBuff
	for i := range s.buffs {
		if (includeMapCurses || !s.buffs[i].MapCurse) && match(&s.buffs[i]) {
			removed = append(removed, s.buffs[i])
			continue
		}
		kept = append(kept, s.buffs[i])
	}
	s.buffs = kept
	if len(removed) == 0 {
		return
	}
	for _, b := range removed {
		s.removeElement(b)
		w := packet.New(packet.BuffRemove)
		w.U32(b.ID)
		s.send(w.MustFinish(), "0x050E applied skill removed "+why)
		s.partyEffect(false, b.SkillID, b.SkillLevel)
	}
	s.syncVisibility()
	s.tickTransform()
	s.sendBuffStats(why)
	if after := s.speeds(); after != before {
		s.broadcastSpeed(after)
	}
}
```

</details>

<details><summary>clearBuffsOnDeath — server/internal/world/skillattack.go</summary>

[Source definition](../../server/internal/world/skillattack.go#L311)

**Field operations in source order** — `w.U32(id)`.

```go
func (s *Session) clearBuffsOnDeath() {
	s.clearOxygen()
	s.statusItemProtection = 0
	s.endMyShop()
	s.deathLoss = s.deathExpLoss()
	duelDeath := s.duelDeathMark
	if duelDeath {
		// A lost duel (m_nVehicleStatus -1): no EXP loss, and
		// skills above 200 (except NPC skills) stay.
		s.deathLoss, s.duelDeathMark = -1, false
	}
	s.startRebirthTimer()
	kept := s.buffs[:0]
	var removed []uint32
	var gone []ActiveBuff
	for _, b := range s.buffs {
		if b.MapCurse || (duelDeath && b.SkillID > 200 && b.SkillLevel != db.NPCSkillWireLevel) {
			kept = append(kept, b)
			continue
		}
		if d := db.MustDefs().EffectSkill(b.SkillID, b.SkillLevel); d != nil && d.KeepOnDeath {
			kept = append(kept, b)
			continue
		}
		removed = append(removed, b.ID)
		gone = append(gone, b)
	}
	s.buffs = kept
	s.syncVisibility()
	for _, id := range removed {
		w := packet.New(packet.BuffRemove)
		w.U32(id)
		s.send(w.MustFinish(), "0x050E buff removed by death")
	}
	for _, b := range gone {
		s.partyEffect(false, b.SkillID, b.SkillLevel)
	}
	if len(removed) > 0 {
		s.sendBuffStats("after death")
	}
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

<details><summary>Apply — internal/game/state.go:682</summary>

[Source branch](../../internal/game/state.go#L682)

```go
case proto.BuffRemove:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return fail(err)
		}
		s.removeBuff(id)
		s.LastBuffRemoved = id
```

</details>

## Opcode 050f

**`0x050F` — SkillKeep**

Sends the maintained skill-effect state.

Declarations: [packet.SkillKeep](../../server/internal/packet/packet.go#L128), [proto.SkillKeep](../../internal/proto/opcodes.go#L111).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [applyFixedHit (server/internal/world/firethorn.go)](../../server/internal/world/firethorn.go#L102), [tickPeriodicHeal (server/internal/world/periodic_healing.go)](../../server/internal/world/periodic_healing.go#L16), [tickDebuffs (server/internal/world/playereffects.go)](../../server/internal/world/playereffects.go#L282)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L936), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L65), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L78), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L311)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>applyFixedHit — server/internal/world/firethorn.go</summary>

[Source definition](../../server/internal/world/firethorn.go#L102)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U16(h.Skill.SkillID)` → `w.U8(h.Skill.SkillLevel)` → `w.U16(uint16(min(v, 65535)))`.

```go
func (s *Session) applyFixedHit(h pendingUserHit) bool {
	ch := s.char
	damage := h.Damage
	var back [3]uint32
	if damage[0]+damage[1]+damage[2] > 0 && s.reflects(min(int(h.Skill.Kind), 2), nil) {
		back, damage = damage, [3]uint32{} // a mirror returns the fixed damage to its caster
	}
	killed := false
	if back == ([3]uint32{}) {
		killed = s.takeUserSkillDamage(h.AttackerID, damage)
	}
	shown := damage
	if shown[0] > 0 { // Health Assistant moved part of it to SP / MP
		shown = [3]uint32{s.assisted[0], shown[1] + s.assisted[1], shown[2] + s.assisted[2]}
	}
	w := packet.New(packet.SkillKeep)
	w.U32(ch.ID)
	w.U16(h.Skill.SkillID)
	w.U8(h.Skill.SkillLevel)
	for _, v := range shown {
		w.U16(uint16(min(v, 65535)))
	}
	sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius, w.MustFinish(), "0x050F fire thorn damage")
	if back != ([3]uint32{}) {
		s.mirrorDamage(h.AttackerID, 0, back)
		return false
	}
	s.afterUserDamage(h.AttackerID, killed)
	return killed
}
```

</details>

<details><summary>tickPeriodicHeal — server/internal/world/periodic_healing.go</summary>

[Source definition](../../server/internal/world/periodic_healing.go#L16)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U16(b.SkillID)` → `w.U8(b.SkillLevel)` → `w.U16(uint16(min(hp, 65535)))` → `w.U16(uint16(min(mp, 65535)))` → `w.U16(uint16(min(sp, 65535)))`.

```go
func (s *Session) tickPeriodicHeal(b *ActiveBuff, now time.Time) {
	if b.nextTickAt.IsZero() {
		return
	}
	start := b.nextTickAt.Add(-periodicHealTick)
	elapsed := now.Sub(start).Truncate(periodicHealTick)
	if !b.MapCurse && !now.Before(b.EndsAt) {
		elapsed = b.EndsAt.Sub(start)
	}
	if elapsed <= 0 {
		return
	}
	// Consume every due interval once, including any final partial interval.
	b.nextTickAt = b.nextTickAt.Add(elapsed)
	hp, mp, sp := s.healDelta(periodicHealAmount(b.HealHP, elapsed), periodicHealAmount(b.HealMP, elapsed), periodicHealAmount(b.HealSP, elapsed))
	if hp|mp|sp == 0 {
		return
	}
	s.persist()
	if s.persistenceFailed {
		return
	}
	w := packet.New(packet.SkillKeep)
	w.U32(s.char.ID)
	w.U16(b.SkillID)
	w.U8(b.SkillLevel)
	w.U16(uint16(min(hp, 65535)))
	w.U16(uint16(min(mp, 65535)))
	w.U16(uint16(min(sp, 65535)))
	frame := w.MustFinish()
	const label = "0x050F buff heal tick"
	s.send(frame, label)
	for _, p := range PlayersNearExcluding(s.char.MapID, s.char.ID, s.char.PosX, s.char.PosZ, CombatRadius) {
		p.Send(frame, label)
	}
	st := s.stats()
	s.send(buildCurrentHitpoints(&st), "0x0521 current hp/mp/sp after buff heal tick")
}
```

</details>

<details><summary>tickDebuffs — server/internal/world/playereffects.go</summary>

[Source definition](../../server/internal/world/playereffects.go#L282)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U16(b.SkillID)` → `w.U8(b.SkillLevel)` → `w.U16(uint16(min(hp, 65535)))` → `w.U16(uint16(min(max(damage[1], 0), 65535)))` → `w.U16(uint16(min(max(damage[2], 0), 65535)))`.

```go
func (s *Session) tickDebuffs(now time.Time) bool {
	if s.invulnerable() {
		return false
	}
	ch := s.char
	effects := append([]ActiveBuff(nil), s.buffs...)
	for i := range effects {
		b := &effects[i]
		if b.Effect != typeEffectDebuff || (b.Detail != detailTimeDamage && b.Detail != detailDeathSentence) {
			continue
		}
		def := db.MustDefs().EffectSkill(b.SkillID, b.SkillLevel)
		if def == nil {
			continue
		}
		expiring := !b.MapCurse && !b.EndsAt.After(now)
		var damage [3]int32
		switch {
		case b.Detail == detailTimeDamage && (expiring || now.Sub(b.prevTick) >= effectTick):
			st := s.stats()
			damage = playerTimeDamage(def, &st, now.Sub(b.prevTick))
			b.prevTick = now
			for j := range s.buffs {
				if s.buffs[j].ID == b.ID {
					s.buffs[j].prevTick = now
					break
				}
			}
		case b.Detail == detailDeathSentence && expiring:
			damage[0] = int32(min(s.stats().CurrentHP, 65535))
		default:
			continue
		}
		if b.CasterUser != 0 && s.safeZoneProtection().protects(s.faction) {
			continue
		}
		if damage[0] > 0 || damage[1] > 0 || damage[2] > 0 {
			s.breakCombatForm()
			s.cancelTravelCast()
			s.breakStealth()
		}
		hp := uint32(max(damage[0], 0))
		sp, mp := uint32(max(damage[1], 0)), uint32(max(damage[2], 0))
		// A mirror also turns periodic damage back on whoever applied it.
		var back [3]uint32
		mirrored := b.Detail == detailTimeDamage && hp+sp+mp > 0 && s.reflects(min(int(def.Kind), 2), nil)
		if mirrored {
			back = [3]uint32{hp, sp, mp}
			hp, sp, mp = 0, 0, 0
			damage = [3]int32{}
		}
		if sp > 0 || mp > 0 {
			s.spendDelta(mp, sp)
			if hp == 0 {
				s.persist()
			}
		}
		var killed bool
		if mirrored {
			// nothing reaches this character
		} else if b.CasterUser != 0 {
			killed = s.takeUserDamage(b.CasterUser, hp)
		} else {
			killed = s.takeMobDamage(pendingDamage{MobGlobalID: b.CasterMob}, hp, nil)
		}
		if hp > 0 { // Health Assistant moved part of it to SP / MP
			hp = s.assisted[0]
			damage[1], damage[2] = damage[1]+int32(s.assisted[1]), damage[2]+int32(s.assisted[2])
		}
		w := packet.New(packet.SkillKeep)
		w.U32(ch.ID)
		w.U16(b.SkillID)
		w.U8(b.SkillLevel)
		w.U16(uint16(min(hp, 65535)))
		w.U16(uint16(min(max(damage[1], 0), 65535)))
		w.U16(uint16(min(max(damage[2], 0), 65535)))
		sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius, w.MustFinish(), "0x050F debuff damage")
		if mirrored {
			s.mirrorDamage(b.CasterUser, b.CasterMob, back)
		}
		if killed {
			if b.CasterUser != 0 {
				s.afterUserDamage(b.CasterUser, true)
			} else {
				s.afterMobDamage(pendingDamage{MobGlobalID: b.CasterMob}, true)
			}
			s.dead, s.autoAttack, s.cast = true, false, nil
			s.clearBuffsOnDeath()
			return true
		}
		st := s.stats()
		s.send(buildCurrentHitpoints(&st), "0x0521 current hp after debuff damage")
	}
	return false
}
```

</details>

<details><summary>DecodePeriodicEffect — internal/proto/periodic.go</summary>

[Source definition](../../internal/proto/periodic.go#L13)

**Field operations in source order** — `r.U32()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodePeriodicEffect(p []byte) (v PeriodicEffect, err error) {
	r := NewReader(p)
	v.Target, v.Skill, v.Level = r.U32(), r.U16(), r.U8()
	v.HP, v.Resource1, v.Resource2 = r.U16(), r.U16(), r.U16()
	return v, r.Err()
}
```

```go
type PeriodicEffect struct {
	Target                   uint32
	Skill                    uint16
	Level                    uint8
	HP, Resource1, Resource2 uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:936</summary>

[Source branch](../../internal/game/state.go#L936)

```go
case proto.SkillKeep, proto.MobPeriodicDamage:
		result, err := proto.DecodePeriodicEffect(p)
		if err != nil {
			return fail(err)
		}
		s.LastPeriodicEffect = result
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:65</summary>

[Source branch](../../internal/app/skill_feedback.go#L65)

```go
case proto.MobPeriodicDamage, proto.SkillKeep:
		r := a.state.LastPeriodicEffect
		target, value = r.Target, r.HP
		// A repeating skill plays its own effect on every target it reaches,
		// selected or not.
		if effect.PeriodicHit(r.Skill) && a.wv != nil {
			if d, ok := a.skillDefinition(r.Skill, r.Level); ok {
				a.startSkillImpact(0, r.Target, effect.AttributeDamageLibrary, effect.AttributeDamageSequence(d.Attribute))
			}
		}
		if target != a.state.SelfID && target != a.state.Target {
			return
		}
		if op == proto.SkillKeep {
			d, ok := a.skillDefinition(r.Skill, r.Level)
			if !ok {
				return
			}
			switch d.Effect {
			case 4:
				label = lblHealing
				if d.Detail == 84 { // Fire Thorn is a buff that hurts
					label = lblDamage
				}
			case 2:
				label = lblHealing
			case 1, 3:
				label = lblDamage
			default:
				return
			}
		}
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:78</summary>

[Source branch](../../internal/app/skill_feedback.go#L78)

```go
if op == proto.SkillKeep {
			d, ok := a.skillDefinition(r.Skill, r.Level)
			if !ok {
				return
			}
			switch d.Effect {
			case 4:
				label = lblHealing
				if d.Detail == 84 { // Fire Thorn is a buff that hurts
					label = lblDamage
				}
			case 2:
				label = lblHealing
			case 1, 3:
				label = lblDamage
			default:
				return
			}
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:311</summary>

[Source branch](../../internal/app/system_chat.go#L311)

```go
case proto.SkillKeep:
		a.periodicSystemChat()
```

</details>

## Opcode 0510

**`0x0510` — SkillCastStarted**

Announces the start of a skill cast so the client can show the cast and animation.

Declarations: [packet.SkillCastStarted](../../server/internal/packet/packet.go#L125), [proto.SkillCastStarted](../../internal/proto/opcodes.go#L108).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [applyRequest (server/internal/world/bots.go)](../../server/internal/world/bots.go#L292), [beginSkill (server/internal/world/skillcast.go)](../../server/internal/world/skillcast.go#L198)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L795), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L140), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L69), [confirmedSkills (internal/app/skill_cooldowns.go)](../../internal/app/skill_cooldowns.go#L14), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L62), [applyWorldPresentation (internal/app/world_packets.go)](../../internal/app/world_packets.go#L279)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>applyRequest — server/internal/world/bots.go</summary>

[Source definition](../../server/internal/world/bots.go#L292)

**Field operations in source order** — `r.U8()` → `r.U16()` → `r.F32()` → `r.F32()` → `r.F32()` → `r.U8()` → `r.U32()` → `w.U32(b.char.ID)` → `w.U32(t.char.ID)` → `w.U16(skill.SkillID)` → `w.U8(skill.SkillLevel)`.

```go
func (a *worldBotArena) applyRequest(i int, payload []byte, target int, now time.Time) {
	b := &a.bots[i]
	received, err := b.wire.request(payload)
	if err != nil {
		a.failed = true
		return
	}
	payload = received
	r := proto.NewReader(payload)
	switch proto.Op(payload) {
	case proto.CharacterMove:
		motion, dir := r.U8(), r.U16()
		x, y, z := r.F32(), r.F32(), r.F32()
		if r.Err() != nil {
			return
		}
		b.char.PosX, b.char.PosY, b.char.PosZ = x, y, z
		b.char.Dir = int16(dir)
		a.emit(buildCharacterMove(&b.char, motion, dir), i, -1)
	case proto.CharacterUserAutoAttack, proto.SkillUseNoTarget:
		if target < 0 || target >= len(a.bots) {
			return
		}
		t := &a.bots[target]
		if t.char.CurrentHP == 0 {
			return
		}
		var skill *db.SkillDef
		if proto.Op(payload) == proto.SkillUseNoTarget {
			slot := int(r.U8())
			if slot >= len(b.skills) {
				return
			}
			skill = b.skills[slot]
		}
		if r.U32() != t.char.ID || r.Err() != nil {
			return
		}
		if skill != nil && skill.ReadyTime > 0 {
			b.castAt = now.Add(time.Duration(skill.ReadyTime) * 250 * time.Millisecond)
			b.castTarget, b.castSkill = target, skill
			w := packet.New(packet.SkillCastStarted)
			w.U32(b.char.ID)
			w.U32(t.char.ID)
			w.U16(skill.SkillID)
			w.U8(skill.SkillLevel)
			a.emit(w.MustFinish(), i, target)
			return
		}
		a.resolveAttack(i, target, skill, now)
	}
}
```

</details>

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

<details><summary>Preview — internal/app/preview.go</summary>

[Source definition](../../internal/app/preview.go#L33)

```go
func (a *App) Preview(name string) error {
	menuPages := map[string]ui.MenuPage{"world-options": ui.MenuMain, "world-graphics": ui.MenuGraphics, "world-sound": ui.MenuSound, "world-user-options": ui.MenuUser, "world-hotkeys": ui.MenuKeys, "world-extra-hotkeys": ui.MenuExtraKeys}
	if page, ok := menuPages[name]; ok {
		if err := a.Preview("world-inventory"); err != nil {
			return err
		}
		a.inventory.open = false
		a.openGameMenu()
		if page == ui.MenuGraphics && a.cfg.ParityCapture {
			a.gameMenu.SetDisplayModes([]platform.DisplayMode{{Width: 1024, Height: 768}, {Width: 1280, Height: 720}})
		}
		a.gameMenu.Open(page)
		return nil
	}
	if name == "world-guild-manage" {
		if err := a.Preview("world-guild-directory"); err != nil {
			return err
		}
		a.state.Guild.ID, a.state.Guild.Name, a.state.Guild.Rank = 1, "Guardians", 1
		return nil
	}
	if name == "world-guild-bank" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Entities[42] = &game.Entity{ID: 42, Kind: game.KindNpc, NpcType: 6, TypeID: 1}
		a.shop.npcID, a.bank.npcID = 42, 42
		a.state.Guild.ID, a.state.Guild.Rank = 1, 1
		a.state.Guild.Bank = map[uint8]proto.InventoryItem{0: {Bag: proto.GuildBankBag, Slot: 0, Type: 25, TypeID: 4, Count: 5}}
		a.bank.guild = true
		return nil
	}
	if name == "world-guild-create" {
		if err := a.Preview("world-guild-directory"); err != nil {
			return err
		}
		a.guildCreateUI.Open()
		a.guildCreateUI.Name.Text = "Guardians"
		a.guildCreateUI.Remark.Text = "Explorers and friends."
		return nil
	}
	if name == "world-guild-directory" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Entities[42] = &game.Entity{ID: 42, Kind: game.KindNpc, NpcType: 11}
		a.shop.npcID = 42
		a.state.Guild.DirectoryReady = true
		a.state.Guild.Directory = map[uint32]proto.GuildInfo{
			1: {ID: 1, Name: "Guardians", Master: "Master", Points: 1250, Remark: "Explorers and friends."},
			2: {ID: 2, Name: "Rangers", Master: "Archer", Points: 700, Remark: "Welcome to the guild."},
		}
		a.guild.directoryDirty, a.guild.directorySelected = true, 1
		return nil
	}
	if name == "world-guild-waiting" {
		if err := a.Preview("world-guild"); err != nil {
			return err
		}
		a.state.Guild.Applicants = map[uint32]proto.GuildCandidate{
			11: {ID: 11, Name: "Candidate", Level: 24, Class: 2},
			12: {ID: 12, Name: "Newcomer", Level: 15, Class: 4},
		}
		a.guild.waiting, a.guild.rosterDirty, a.guild.selected = true, true, 11
		return nil
	}
	if name == "world-guild-notice" {
		if err := a.Preview("world-guild"); err != nil {
			return err
		}
		a.state.Guild.Etin, a.state.Guild.EtinKnown = 1234, true
		a.guildCreateUI.OpenNotice(a.state.Guild.Name, "Explorers and friends.")
		return nil
	}
	if name == "world-guild" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Guild.ID, a.state.Guild.Name, a.state.Guild.Rank = 42, "Guardians", 1
		a.state.Guild.Members = map[uint32]proto.GuildMember{
			1: {ID: 1, Name: "Master", Rank: 1, Level: 60, Class: 0, Online: true},
			2: {ID: 2, Name: "Ally", Rank: 2, Level: 45, Class: 4, Online: true},
			3: {ID: 3, Name: "Friend", Rank: 9, Level: 20, Class: 5},
		}
		a.guild.open, a.guild.rosterDirty = true, true
		a.guild.selected = 3
		return nil
	}
	if name == "world-duel" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Duel.Phase, a.state.Duel.Opponent = game.DuelWager, 42
		a.state.Duel.OwnMoney, a.state.Duel.OtherMoney = 1234, 5678
		a.state.Duel.Own[0].Item = proto.ExchangeItem{Type: 25, TypeID: 4, Count: 3}
		a.state.Duel.Other[1] = proto.ExchangeItem{Type: 25, TypeID: 4, Count: 5}
		return nil
	}
	if name == "world-player-context" {
		if err := a.Preview("world-party"); err != nil {
			return err
		}
		a.playerContext = playerContext{id: 2, x: 260, y: 100, held: -1, open: true}
		return nil
	}
	if name == "world-exchange" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Exchange.Active, a.state.Exchange.PartnerID = true, 42
		a.state.Exchange.OwnMoney, a.state.Exchange.OtherMoney = 1234, 5678
		a.state.Exchange.Own[0].Item = proto.ExchangeItem{Type: 25, TypeID: 4, Count: 3}
		a.state.Exchange.Other[1] = proto.ExchangeItem{Type: 25, TypeID: 4, Count: 5}
		return nil
	}
	if name == "world-npcquest" || name == "world-npcquest-detail" || name == "world-npcquest-reward" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		if err := a.loadQuests(); err != nil {
			return err
		}
		a.state.Entities[42] = &game.Entity{ID: 42, Kind: game.KindNpc, NpcType: 8, TypeID: 83}
		a.shop.npcID = 42
		a.npcQuest = npcQuestView{npc: 42}
		if name == "world-npcquest-detail" {
			a.npcQuest.selected = 1
		}
		if name == "world-npcquest-reward" {
			a.state.Entities[42].TypeID = 53
			a.state.Quests = map[uint16]proto.ActiveQuest{226: {ID: 226, Counters: [3]uint8{5}}}
			a.state.QuestChoosing, a.state.QuestChoice = true, 226
			a.npcQuest.selected, a.npcQuest.ending = 226, true
			a.npcQuestUI.RewardSelected = 1
		}
		return nil
	}
	if name == "world-quest" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		if err := a.loadQuests(); err != nil {
			return err
		}
		a.state.Quests = map[uint16]proto.ActiveQuest{1: {ID: 1, Counters: [3]uint8{2, 0, 0}}}
		a.questLog = questLogView{open: true, selected: 1}
		return nil
	}
	if name == "world-recording" || name == "world-recording-next" {
		a.state = game.New()
		a.state.Phase = game.PhaseInWorld
		a.state.MapID, a.state.SelfID = 19, 1
		a.state.Self.X, a.state.Self.Z = 1703, 1632
		a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "Recording reference", Race: 0, Class: 5, Gender: 0, Height: 2, Face: 1, Hair: 1}
		a.screen = screenWorld
		a.enterWorld()
		if a.wv.world == nil {
			return fmt.Errorf("recording map 19 missing")
		}
		appearance := scene.Appearance{Race: 0, Job: 5, Gender: 0, Height: 2, Face: 1, Hair: 1, Helmet: -1, Upper: 20, Lower: 20, Hand: 20, Foot: 20}
		actor, err := a.buildWorldCharacter(appearance, "000_normal")
		if err != nil {
			return err
		}
		a.wv.self, a.wv.selfAppearance = actor, appearance
		a.wv.facing = render.V3{0, 0, -1}
		a.wv.eye = a.wv.pos.Add(render.V3{0, 1.5, -4})
		if name == "world-recording-next" {
			actor.Time = 1.0 / 60
		}
		return nil
	}
	if name == "world-fog" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		v := a.wv
		v.pos = render.V3{1024, v.world.Height(1024, 1024), 1024}
		v.eye = v.pos.Add(render.V3{0, 90, -180})
		return nil
	}
	if name == "world-party" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Pools = proto.Pools{HP: 250, MP: 50, SP: 100}
		a.state.Details.MaxHP, a.state.Details.MaxMP, a.state.Details.MaxSP = 300, 100, 150
		slot := a.state.Slots[0]
		slot.Name, slot.Level = "Fighter", 4
		a.state.Slots[0] = slot
		a.state.Party.Leader = 1
		for i, name := range []string{"Fighter", "Defender", "Ranger", "Archer", "Mage", "Priest"} {
			a.state.Party.Members = append(a.state.Party.Members, proto.PartyMember{ID: uint32(i + 1), Name: name, Level: uint16(4 + i), Class: uint8(i), HP: 150, MaxHP: 300, MP: 50, MaxMP: 100, SP: 100, MaxSP: 150})
		}
		return nil
	}
	if name == "world-shadow" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.wv.eye = a.wv.pos.Add(render.V3{3, 7, -7})
		a.wv.snapRenderedCamera()
		return nil
	}
	if name == "world-water" || name == "world-water-next" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		v := a.wv
		v.place(render.V3{1100, v.world.Height(1100, 420), 420})
		v.eye = v.pos.Add(render.V3{0, 25, -20})
		v.snapRenderedCamera()
		if name == "world-water-next" {
			v.world.Update(.12)
		}
		return nil
	}
	if name == "world-map" || name == "world-map-zoom" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		v := a.mapState()
		v.full = true
		if name == "world-map-zoom" {
			v.zoom, v.u, v.v = 2, .35, .8
		}
		return nil
	}
	if name == "chars-delete" || name == "chars-restore" || name == "create-error" {
		base := "chars"
		if name == "create-error" {
			base = "create"
		}
		if err := a.Preview(base); err != nil {
			return err
		}
		if name == "create-error" {
			a.create.Name.Text = "ExistingHero"
			a.accountMessage.Open(a.tr(5046), false)
		} else {
			ch := a.state.Slots[0]
			ch.PendingDelete = name == "chars-restore"
			a.state.Slots[0] = ch
			a.chars.SetChars(a.state.Slots)
			a.confirmCharacterRemoval(ch)
		}
		return nil
	}
	if name == "create-face" || name == "create-fury-face" || name == "chars-face" || name == "chars-turned" || name == "create-turned" {
		base := name[:strings.LastIndex(name, "-")]
		if err := a.Preview(base); err != nil {
			return err
		}
		nav := &a.chars.Navigation
		if a.creating {
			nav = &a.create.Navigation
		}
		nav.Face = strings.HasSuffix(name, "-face")
		if !nav.Face {
			nav.Angle = .8
		}
		if !a.creating {
			if actor := a.selectActor(a.selectWorld(false)); actor != nil {
				actor.ReleaseAction()
				actor.SetClip("000_normal")
			}
		}
		return nil
	}
	if name == "create-fury" || name == "create-elf" {
		if err := a.Preview("create"); err != nil {
			return err
		}
		if name == "create-fury" {
			a.create.Open(0, 1)
		} else {
			a.create.Draft.Race, a.create.Draft.Class, a.create.Draft.Gender = 1, 4, 1
		}
		return nil
	}

	if name == "world-shop-quantity" {
		if err := a.Preview("world-shop-inventory"); err != nil {
			return err
		}
		a.shop.quantity = &tradeQuantity{npcID: 11, buy: true}
		a.quantityUI.Open(700, 400, 1024, 768, 20)
		return nil
	}

	if name == "world-shop-drag" {
		if err := a.Preview("world-shop-inventory"); err != nil {
			return err
		}
		a.inventory.selected = false
		a.shop.dragging = true
		a.lastMouseX, a.lastMouseY = 900, 420
		return nil
	}

	switch name {
	case "world-stream", "world-eager", "world-stream-seam", "world-eager-seam":
		a.state = game.New()
		a.state.Phase = game.PhaseInWorld
		a.state.MapID, a.state.SelfID = 1, 1
		a.state.Self.X, a.state.Self.Y, a.state.Self.Z = 583.05, 78.56, 1767.63
		a.state.Slots[0] = proto.CharacterSlot{ID: 1, Race: 0, Class: 0, Height: 2}
		if strings.HasSuffix(name, "-seam") {
			a.state.Self.X, a.state.Self.Z = 1024, 1024
		}
		a.screen = screenWorld
		a.enterWorld()
		if strings.HasPrefix(name, "world-eager") && a.loadMap == nil {
			a.wv.world.Close()
			var err error
			a.wv.world, err = scene.LoadField(a.assets, "1")
			if err != nil {
				return err
			}
		}
	case "faction":
		a.state = game.New()
		a.state.Phase = game.PhaseFaction
		a.screen = screenCharacters
		a.factionUI.Reset()
	case "login":
		a.login.ID.Text, a.login.Password.Text = "admin1", "secret"
	case "login-settled":
		a.login.ID.Text, a.login.Password.Text = "admin1", "secret"
		if ls := a.loginBackdrop(); ls != nil {
			ls.Camera.Skip()
		}
	case "servers":
		a.servers.Servers = []proto.Server{
			{ID: 1, Name: "Rapture", Users: 10, Capacity: 100},
			{ID: 2, Name: "Busy", Users: 50, Capacity: 100},
			{ID: 3, Name: "Normal", Users: 40, Capacity: 100},
			{ID: 4, Name: "Full", Users: 90, Capacity: 100},
			{ID: 5, Name: "Closed", Status: 2},
		}
		a.servers.Selected = 0
		a.screen = screenServers
	case "world-players", "world-mobs", "world-inventory", "world-skills", "world-shop", "world-death", "world-equipment", "world-hud", "world-chat", "world-status", "world-status-expanded", "world-cast", "world-effect", "world-mesh", "world-projectile", "world-impact", "world-direct-impact", "world-self-effect", "world-shop-inventory", "world-appearance":
		a.state = game.New()
		a.state.Phase = game.PhaseInWorld
		a.state.SelfID = 1
		a.screen = screenWorld
		a.wv = &worldView{world: a.selectWorld(false), pos: selectActorPos, facing: render.V3{0, 0, 1}, eye: selectActorPos.Add(render.V3{0, 2, -7})}
		if name == "world-status" || name == "world-status-expanded" {
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "Status preview", Level: 4, Class: 0, Str: 24, Dex: 17, Rec: 19, Int: 8, Wis: 11, Luc: 13}
			a.state.Details = proto.Details{StatPoint: 12, SkillPoint: 5, MaxHP: 1234, MaxMP: 567, MaxSP: 890, Exp: 250, NextExp: 1000}
			a.state.Pools = proto.Pools{HP: 1234, MP: 567, SP: 890}
			a.state.Stats = proto.AdditionalStats{MinAttack: 123, MaxAttack: 145, MinMagic: 20, MaxMagic: 25, Defense: 60, Resistance: 30}
			a.state.StatsKnown = true
			a.status.open = true
			a.statusUI.Expanded = name == "world-status-expanded"
			if a.statusUI.Expanded {
				a.statusUI.Draft = proto.StatPoints{2, 1, 0, 0, 0, 0}
			}
		}
		if name == "world-chat" {
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "Chat preview", Level: 4}
			a.state.Chat = append(a.state.Chat, game.ChatLine{Text: "System message preview."})
			for i := 1; i <= 12; i++ {
				a.state.Chat = append(a.state.Chat, game.ChatLine{Op: proto.ChatNormal, Sender: "Player2", Text: fmt.Sprintf("Message %d: the chat keeps a readable history.", i)})
			}
			a.state.Chat = append(a.state.Chat, game.ChatLine{Op: proto.ChatNormal, Sender: "Player3", Text: "A longer message wraps onto another line instead of disappearing outside the window."})
			a.chatOpen, a.chatInput.Text = true, "/party Ready to go?"
			a.chatUI.KeepCaretVisible = a.cfg.ParityCapture
		}
		for i := uint32(0); i < 2; i++ {
			a.state.Entities[i+2] = &game.Entity{Kind: game.KindUser, ID: i + 2, X: selectActorPos[0] + float32(i)*1.5, Y: selectActorPos[1], Z: selectActorPos[2], Shape: &proto.UserShape{ID: i + 2, Name: fmt.Sprintf("Player%d", i+2), Race: uint8(i), Gender: uint8(i), Class: 3 * uint8(i), Height: 2}}
		}
		if name == "world-mobs" || name == "world-inventory" || name == "world-skills" {
			a.state.Entities = map[uint32]*game.Entity{}
			a.state.Target = 12
			for i := uint32(1); i <= 3; i++ {
				a.state.Entities[i+10] = &game.Entity{Kind: game.KindMob, ID: i + 10, TypeID: uint16(i), X: selectActorPos[0] + float32(i-2)*2, Y: selectActorPos[1], Z: selectActorPos[2]}
			}
		}
		if name == "world-appearance" {
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "Preview", Level: 40, Race: 1, Gender: 1, Class: 2, Hair: 1, Face: 2, Height: 2}
			a.state.Inventory[[2]uint8{1, 0}] = proto.InventoryItem{Bag: 1, Slot: 0, Type: 25, TypeID: 7, Count: 1}
			a.items = map[sdata.ItemKey]*sdata.Item{{Type: 25, TypeID: 7}: {Special: 45}}
			a.openAppearanceEditor([2]uint8{1, 0})
		}
		if name == "world-hud" {
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "HUD preview", Level: 4}
			a.state.Pools = proto.Pools{HP: 167, MP: 44, SP: 55}
			a.state.Details.MaxHP, a.state.Details.MaxMP, a.state.Details.MaxSP = 334, 88, 220
			a.state.Details.Exp, a.state.Details.PrevExp, a.state.Details.NextExp = 450, 300, 900
			a.state.Entities[11] = &game.Entity{Kind: game.KindMob, ID: 11, TypeID: 2009, HP: 75, HealthKnown: true, X: selectActorPos[0] + 2, Y: selectActorPos[1], Z: selectActorPos[2]}
			a.state.Target = 11
			a.state.Skills[1] = proto.LearnedSkill{ID: 30, Level: 1, Number: 1}
			a.skills.cooldowns = map[uint16]float64{30: a.clock + 5}
			a.state.Skills[2] = proto.LearnedSkill{ID: 3, Level: 1, Number: 2}
			a.state.Skills[3] = proto.LearnedSkill{ID: 42, Level: 1, Number: 3}
			a.state.Inventory[[2]uint8{1, 0}] = proto.InventoryItem{Bag: 1, Slot: 0, Type: 25, TypeID: 4, Count: 3}
			a.state.QuickSlots = []proto.QuickSlot{{Bar: 0, Slot: 0, Bag: 100, Number: 1}, {Bar: 0, Slot: 1, Bag: 100, Number: 2}, {Bar: 0, Slot: 2, Bag: 1, Number: 0}, {Bar: 0, Slot: 9, Bag: 100, Number: 3}}
		}
		if name == "world-cast" {
			sh := a.state.Entities[2].Shape
			sh.Class = 5
			sh.Name = "Casting Ice Arrow"
			delete(a.state.Entities, 3)
			a.prepareRemotePlayers()
			actor := a.playerActor(2)
			if actor == nil {
				return fmt.Errorf("%s: missing preview actor", name)
			}
			a.state.LastCast = proto.SkillCast{Source: 2, Target: 2, ID: 37, Level: 1}
			a.confirmedAnimation(proto.NewWriter(proto.SkillCastStarted).Bytes())
			a.confirmedEffects(proto.NewWriter(proto.SkillCastStarted).Bytes())
			if !actor.ActionActive() {
				return fmt.Errorf("cast preview: native ready action missing")
			}
		}
		if name == "world-projectile" || name == "world-impact" {
			sh := a.state.Entities[2].Shape
			sh.Class = 5
			sh.Name = "Ice Arrow"
			delete(a.state.Entities, 3)
			a.prepareRemotePlayers()
			if a.playerActor(2) == nil {
				return fmt.Errorf("%s: missing preview actor", name)
			}
			a.state.Entities[11] = &game.Entity{Kind: game.KindMob, ID: 11, TypeID: 2009, X: selectActorPos[0] + 3, Y: selectActorPos[1], Z: selectActorPos[2]}
			a.state.LastSkill = proto.SkillResult{Source: 2, Target: 11, ID: 37, Level: 1, HP: 57}
			packet := proto.NewWriter(proto.SkillUse).Bytes()
			a.confirmedAnimation(packet)
			a.confirmedEffects(packet)
			if len(a.wv.projectiles) != 1 {
				return fmt.Errorf("projectile preview: Ice Arrow did not launch")
			}
			if name == "world-projectile" {
				a.wv.projectiles[0].age = -.25
			}
		}
		if name == "world-direct-impact" || name == "world-self-effect" {
			sh := a.state.Entities[2].Shape
			sh.Name = "Double Damage"
			if name == "world-self-effect" {
				sh.Name = "Bash"
			}
			delete(a.state.Entities, 3)
			a.prepareRemotePlayers()
			if a.playerActor(2) == nil {
				return fmt.Errorf("%s: missing preview actor", name)
			}
			a.state.Entities[11] = &game.Entity{Kind: game.KindMob, ID: 11, TypeID: 2009, X: selectActorPos[0] + 3, Y: selectActorPos[1], Z: selectActorPos[2]}
			r := proto.SkillResult{Source: 2, Target: 11, ID: 57, Level: 1, HP: 57}
			if name == "world-self-effect" {
				r.ID, r.Target, r.HP = 30, 2, 0
			}
			a.state.LastSkill = r
			packet := proto.NewWriter(proto.SkillUse).Bytes()
			a.confirmedAnimation(packet)
			a.confirmedEffects(packet)
			if len(a.wv.impacts)+len(a.wv.impactCues) != 1 || len(a.wv.projectiles) != 0 {
				return fmt.Errorf("direct effect preview: skill %d did not create one target effect", r.ID)
			}
			if name == "world-direct-impact" && len(a.wv.impactCues) != 1 {
				return fmt.Errorf("direct effect preview: Double Damage did not wait for ALT contact")
			}
		}
		if name == "world-effect" || name == "world-mesh" {
			file := "Effect/CA_ice.EFT"
			if name == "world-mesh" {
				file = "Effect/EnergyBlackhole.EFT"
			}
			var err error
			a.wv.effect, err = scene.LoadEffect(a.assets, file, 0)
			if err != nil {
				return err
			}
			a.wv.effect.Origin = selectActorPos.Add(render.V3{0, 1, 0})
			if name == "world-mesh" {
				// EnergyBlackhole's animated mesh starts at t=1.5 seconds.
				for i := 0; i < 6; i++ {
					a.wv.effect.Update(.25)
				}
			}
			a.state.Entities = map[uint32]*game.Entity{}
		}
		if name == "world-inventory" || name == "world-shop-inventory" {
			a.inventory = inventoryView{open: true, bag: 1, selected: true, source: [2]uint8{1, 0}}
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Race: 0, Class: 0, Height: 2}
			a.state.InventoryReady = true
			a.state.Inventory[[2]uint8{0, 5}] = proto.InventoryItem{Bag: 0, Slot: 5, Type: 1, TypeID: 1, Count: 1}
			a.state.Inventory[[2]uint8{0, 6}] = proto.InventoryItem{Bag: 0, Slot: 6, Type: 19, TypeID: 1, Count: 1}
			a.state.Inventory[[2]uint8{1, 0}] = proto.InventoryItem{Bag: 1, Slot: 0, Type: 1, TypeID: 1, Count: 1}
			a.state.Inventory[[2]uint8{1, 1}] = proto.InventoryItem{Bag: 1, Slot: 1, Type: 25, TypeID: 4, Count: 3}
			a.state.Inventory[[2]uint8{1, 2}] = proto.InventoryItem{Bag: 1, Slot: 2, Type: 19, TypeID: 1, Count: 1}
		}
		if name == "world-skills" {
			a.skills.open = true
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Race: 0, Class: 0, Level: 1}
			a.state.Details.SkillPoint = 5
		}
		if name == "world-shop" || name == "world-shop-inventory" {
			a.state.Entities = map[uint32]*game.Entity{11: {Kind: game.KindNpc, ID: 11, NpcType: 1, TypeID: 1, X: selectActorPos[0], Y: selectActorPos[1], Z: selectActorPos[2]}}
			a.shop.npcID = 11
		}
		if name == "world-death" {
			a.state.Entities[2].Dead = true
			// Let the fall finish so the standing spirit appears next to the body.
			a.frameDT = .1
			for i := 0; i < 40; i++ {
				a.clock += .1
				a.prepareRemotePlayers()
			}
		}
		if name == "world-equipment" {
			a.wv.eye = selectActorPos.Add(render.V3{0, 2, 7})
			a.state.Entities[2].Shape.Class = 1
			a.state.Entities[2].Shape.Equipment[5] = [3]uint8{1, 1, 0}
			a.state.Entities[2].Shape.Equipment[6] = [3]uint8{19, 1, 0}
			a.state.Entities[3].Shape.Equipment[5] = [3]uint8{11, 1, 0}
		}
	case "create":
		a.state = game.New()
		a.state.Phase = game.PhaseCharSelect
		a.screen = screenCharacters
		a.create.Open(0, 0)
		a.creating = true
	case "chars":
		a.state = game.New()
		a.state.Phase = game.PhaseCharSelect
		a.state.Slots[0] = proto.CharacterSlot{Slot: 0, ID: 1, Name: "Interloper", Level: 60, Race: 0, Class: 0, MapID: 42, Hair: 1, Face: 1, Height: 2}
		a.state.Slots[1] = proto.CharacterSlot{Slot: 1, ID: 2, Name: "Valiant", Level: 60, Class: 1, MapID: 1}
		a.state.Slots[3] = proto.CharacterSlot{Slot: 3, ID: 4, Name: "Sylvan", Level: 12, Class: 4, MapID: 3}
		a.screen = screenCharacters
		a.chars.SetChars(a.state.Slots)
		a.world = nil
		return nil
	default:
		return fmt.Errorf("unknown preview %q", name)
	}
	return nil
}
```

</details>

<details><summary>DecodeSkillCast — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L117)

**Field operations in source order** — `r.U32()` → `r.U32()` → `r.U16()` → `r.U8()`.

```go
func DecodeSkillCast(p []byte) (m SkillCast, err error) {
	r := NewReader(p)
	m.Source, m.Target, m.ID, m.Level = r.U32(), r.U32(), r.U16(), r.U8()
	return m, r.Err()
}
```

```go
type SkillCast struct {
	Source, Target uint32
	ID             uint16
	Level          uint8
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:795</summary>

[Source branch](../../internal/game/state.go#L795)

```go
case proto.SkillCastStarted:
		cast, err := proto.DecodeSkillCast(p)
		if err != nil {
			return fail(err)
		}
		s.LastCast = cast
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:140</summary>

[Source branch](../../internal/app/audio.go#L140)

```go
case proto.SkillCastStarted:
		r := a.state.LastCast
		a.playSkillSound(r.Source, r.ID, r.Level, true)
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:69</summary>

[Source branch](../../internal/app/combat_animation.go#L69)

```go
case proto.SkillCastStarted:
		r := a.state.LastCast
		// The server may require preparation even when local SData says
		// instant. Its cast-start supersedes the predicted release and clock.
		if r.Source == a.state.SelfID {
			v.requestedSkill = nil
			v.requestedSkills = nil
		}

		if actor := a.playerActor(r.Source); actor != nil {
			a.loadSkills()
			d, _ := a.skillDefinition(r.ID, r.Level)
			a.faceSkillTarget(r.Source, r.Target)
			actor.PlayCast(scene.SkillCastAction(d.Animation, d.Effect), float32(d.ReadyTime)*.25)
		}
```

</details>

<details><summary>confirmedSkills — internal/app/skill_cooldowns.go:14</summary>

[Source branch](../../internal/app/skill_cooldowns.go#L14)

```go
case proto.SkillCastStarted:
		c, cast := a.state.LastCast, &a.revolver.cast
		if cast.deadline != 0 && c.Source == a.state.SelfID && cast.skill == (sdata.SkillKey{ID: c.ID, Level: c.Level}) {
			cast.preparing, cast.deadline = true, a.clock+15
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:62</summary>

[Source branch](../../internal/app/skill_effects.go#L62)

```go
case proto.SkillCastStarted:
		r := a.state.LastCast
		a.stopCastEffects(r.Source)
		a.loadSkills()
		d := a.skillDefs[sdata.SkillKey{ID: r.ID, Level: r.Level}]
		file := effect.CastLibrary(r.ID)
		until := float64(0) // Unknown duration: wait for the authoritative result.
		if d.ReadyTime > 0 {
			until = a.clock + float64(d.ReadyTime)*.25
		}
		for hand := 0; hand < 2; hand++ {
			x := a.loadSkillEffect(file, 1)
			if x == nil {
				return
			}
			if !a.personalEffect(r.Source) && len(v.castEffects) >= 16 {
				oldestRemote := slices.IndexFunc(v.castEffects, func(cast castEffect) bool { return !a.personalEffect(cast.source) })
				if oldestRemote < 0 {
					return
				}
				v.castEffects = slices.Delete(v.castEffects, oldestRemote, oldestRemote+1)
			}
			v.castEffects = append(v.castEffects, castEffect{r.Source, hand, until, x})
		}
```

</details>

<details><summary>applyWorldPresentation — internal/app/world_packets.go:279</summary>

[Source branch](../../internal/app/world_packets.go#L279)

```go
if op == proto.SkillCastStarted && a.state.Self.Mounted && a.state.LastCast.Source == a.state.SelfID {
		return
	}
```

</details>

## Opcode 0511

**`0x0511` — SkillUseNoTarget**

Requests or broadcasts use of a skill that takes no explicit target.

Declarations: [packet.SkillUseNoTarget](../../server/internal/packet/packet.go#L150), [proto.SkillUseNoTarget](../../internal/proto/opcodes.go#L134).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L22), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L272)

**S→C serializers:** [buildSkillUseResult (server/internal/world/skillcast.go)](../../server/internal/world/skillcast.go#L121)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L948), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L143), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L90), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L55), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L31), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L234), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L261)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSkillUseResult — server/internal/world/skillcast.go</summary>

[Source definition](../../server/internal/world/skillcast.go#L121)

**Field operations in source order** — `w.U8(result)` → `w.U32(sender)` → `w.U32(target)` → `w.U16(skillID)` → `w.U8(level)` → `w.U16(hp)` → `w.U16(sp)` → `w.U16(mp)`.

```go
func buildSkillUseResult(op packet.Opcode, result uint8, sender, target uint32, skillID uint16, level uint8, hp, sp, mp uint16) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(sender)
	w.U32(target)
	w.U16(skillID)
	w.U8(level)
	w.U16(hp)
	w.U16(sp)
	w.U16(mp)
	return w.MustFinish()
}
```

</details>

<details><summary>UseSkillPacket — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L89)

**Field operations in source order** — `w.U8(number)` → `w.U32(target)`.

```go
func UseSkillPacket(number uint8, target uint32, userTarget bool) []byte {
	op := SkillUse
	if userTarget {
		op = SkillUseNoTarget
	}
	w := NewWriter(op)
	w.U8(number)
	w.U32(target)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeSkillResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L123)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillResult(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	if Op(p) == MobSkillUse || Op(p) == MobSkillDrain {
		m.AttackSlot = r.U8()
	}
	m.ID, m.Level = r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if Op(p) == SkillUserDrain || Op(p) == SkillMobDrain || Op(p) == MobSkillDrain {
		m.HealedHP, m.HealedSP, m.HealedMP = r.U16(), r.U16(), r.U16()
	}
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill result: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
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

<details><summary>handleUseSkill — server/internal/world/skillcast.go</summary>

[Source definition](../../server/internal/world/skillcast.go#L171)

**Field operations in source order** — `packet.U32(p[3:])` → `packet.U32(p[3:])`.

```go
func (s *Session) handleUseSkill(op packet.Opcode, p []byte) {
	if len(p) < 7 || s.char == nil {
		return
	}
	s.cancelMove()
	ch := s.char
	number := p[2]
	if op == packet.SkillUseNoTarget && number == 0xff {
		id, _ := packet.U32(p[3:])
		s.cancelBuff(id)
		return
	}
	target, _ := packet.U32(p[3:])
	s.pendingSkill = nil
	s.cancelVehicleCast()
	if s.ridingVehicle() || s.cast != nil || s.cannotAct() || s.evolutionGrant != 0 {
		s.log.Printf("GX Server World rejected skill use (mounted, casting, stunned or asleep) character_id=%d", ch.ID)
		return
	}
	k, def, ok := s.knownSkill(number)
	if !ok {
		s.log.Printf("GX Server World rejected skill use: no skill in slot number=%d", number)
		return
	}
	s.beginSkill(op, k, def, target, 0, p)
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

<details><summary>dispatch — server/internal/world/dispatch.go:272</summary>

[Source branch](../../server/internal/world/dispatch.go#L272)

```go
case packet.SkillUse, packet.SkillUseNoTarget:
		s.handleUseSkill(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:948</summary>

[Source branch](../../internal/game/state.go#L948)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		result, err := proto.DecodeSkillResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkill = result
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:143</summary>

[Source branch](../../internal/app/audio.go#L143)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		r := a.state.LastSkill
		a.playSkillHealSound(r)
		if r.Result <= 4 && !(r.Result == 3 && r.Target == 0) {
			a.playSkillSound(r.Source, r.ID, r.Level, false)
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:90</summary>

[Source branch](../../internal/app/combat_animation.go#L90)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		r := a.state.LastSkill
		if r.Source == a.state.SelfID && a.state.Self.Mounted {
			return
		}
		if r.Source == a.state.SelfID && r.Result <= 4 && !(r.Result == 3 && r.Target == 0) {
			a.confirmSkillStop(r.Target)
		}
		if prediction, current := a.takeInstantPrediction(r); prediction != nil {
			if current {
				v.requestedSkill = nil
				if r.Result > 4 || r.Result == 3 && r.Target == 0 {
					v.releaseSkillAction()
				}
			}
			return
		}
		predicted := a.matchingRequestedSkill(r)
		if r.Source == a.state.SelfID && v.requestedSkill != nil && !predicted {
			// An older area/multi-hit reply cannot replace a newer predicted combo.
			return
		}
		if r.Source == a.state.SelfID {
			v.requestedSkill = nil
		}
		if predicted {
			if r.Result > 4 || r.Result == 3 && r.Target == 0 {
				a.wv.releaseSkillAction()
			} else {
				return
			}
		}
		if actor := a.playerActor(r.Source); actor != nil {
			actor.CancelCast()
		}
		if r.Result > 4 || r.Result == 3 && r.Target == 0 {
			return
		}
		if actor := a.playerActor(r.Source); actor != nil {
			a.loadSkills()
			d, ok := a.skillDefs[sdata.SkillKey{ID: r.ID, Level: r.Level}]
			if !ok {
				return
			}
			if r.ID == 56 && v.dashes[r.Source].Source != 0 {
				return
			}
			weapon := a.playerWeapon(r.Source)
			a.faceSkillTarget(r.Source, r.Target)
			a.attackVariant++
			actor.PlaySkillAction(r.ID, scene.SkillAction(d.Animation, d.Attack, d.Effect, weapon, a.attackVariant))
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:55</summary>

[Source branch](../../internal/app/skill_effects.go#L55)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		a.stopCastEffects(a.state.LastSkill.Source)
		a.startSkillResultEffects(a.state.LastSkill)
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:31</summary>

[Source branch](../../internal/app/skill_feedback.go#L31)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.Result > 3 || r.Target == 0 {
			return
		}
		source, target, value = r.Source, r.Target, r.HP
		critical = r.Result == 1
		visible := source == a.state.SelfID || target == a.state.SelfID || target == a.state.Target
		if visible && r.Result < 3 {
			a.showDrainRecovery(r.Source, r.HealedHP, r.HealedSP, r.HealedMP, critical)
		}
		d, ok := a.skillDefinition(r.ID, r.Level)
		if a.wv != nil && ok {
			secondary := op == proto.SkillPartyMember || op == proto.SkillMobOther
			if a.queuePhysicalSkill(r, d, secondary) || a.deliverMeleeSkillHit(r, d, secondary) {
				return
			}
			if d.Effect == 1 || d.Effect == 3 || d.Effect == 5 {
				a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
			}
		}
		a.playEntitySound(r.Target, skillHitSound(r))
		if r.Result == 3 {
			label = lblMiss
		} else if ok && d.Effect == 2 {
			label = lblHealing
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:234</summary>

[Source branch](../../internal/app/system_chat.go#L234)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := s.LastSkill
		if r.Source != s.SelfID && r.Target != s.SelfID {
			return
		}
		if r.Result == 4 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1100, map[string]string{"s": skillName(r.ID, r.Level)})
			}
			return
		}
		if r.Result > 3 {
			switch r.Result {
			case 5:
				a.systemMessage(1, 233, nil)
			case 11:
				a.systemMessage(1, 317, nil)
			}
			return
		}
		level := r.Level
		if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
		def, _ := a.skillDefinition(r.ID, level)
		name := def.Name
		target := a.chatEntityName(r.Target)
		if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
		if r.Result == 3 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1108, map[string]string{"s": name, "t": target})
			} else {
				a.systemMessage(1, 1306, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
			}
			return
		}
		id := 1101
		if r.Result == 1 {
			id = 1102
		}
		if def.Effect == 2 {
			id = 1104
			if r.Target == s.SelfID {
				id = 1103
			}
		}
		style := uint8(0)
		if r.Source != s.SelfID {
			style = 1
			id = 1301
			if r.Result == 1 {
				id = 1302
			}
			if def.Effect == 2 {
				id = 1303
				style = 4
			}
		}
		if r.HP == 0 && r.MP == 0 && r.SP == 0 {
			notice := 1106
			if r.Source != s.SelfID {
				notice = 1305
			}
			a.systemMessage(style, notice, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source)})
			return
		}
		for poolIndex, amount := range []uint16{r.HP, r.MP, r.SP} {
			if amount > 0 {
				a.combatMessage(style, id, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(amount)), "hp": a.combatPoolLabel(poolIndex, def.Effect != 2)})
			}
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:261</summary>

[Source branch](../../internal/app/system_chat.go#L261)

```go
if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
```

</details>

## Opcode 0512

**`0x0512` — SkillUserDrain**

Reports a skill drain involving a player target.

Declarations: [proto.SkillUserDrain](../../internal/proto/opcodes.go#L135).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildDrainPacket (server/internal/world/skillattack.go)](../../server/internal/world/skillattack.go#L287)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L948), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L143), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L90), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L55), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L31), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L234), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L261)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildDrainPacket — server/internal/world/skillattack.go</summary>

[Source definition](../../server/internal/world/skillattack.go#L287)

**Field operations in source order** — `w.U8(result)` → `w.U32(sender)` → `w.U32(target)` → `w.U16(skillID)` → `w.U8(level)` → `w.U16(v)` → `w.U16(v)`.

```go
func buildDrainPacket(op packet.Opcode, result uint8, sender, target uint32, skillID uint16, level uint8, damage, healed [3]uint16) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(sender)
	w.U32(target)
	w.U16(skillID)
	w.U8(level)
	for _, v := range damage {
		w.U16(v)
	}
	for _, v := range healed {
		w.U16(v)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSkillResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L123)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillResult(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	if Op(p) == MobSkillUse || Op(p) == MobSkillDrain {
		m.AttackSlot = r.U8()
	}
	m.ID, m.Level = r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if Op(p) == SkillUserDrain || Op(p) == SkillMobDrain || Op(p) == MobSkillDrain {
		m.HealedHP, m.HealedSP, m.HealedMP = r.U16(), r.U16(), r.U16()
	}
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill result: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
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

<details><summary>Apply — internal/game/state.go:948</summary>

[Source branch](../../internal/game/state.go#L948)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		result, err := proto.DecodeSkillResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkill = result
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:143</summary>

[Source branch](../../internal/app/audio.go#L143)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		r := a.state.LastSkill
		a.playSkillHealSound(r)
		if r.Result <= 4 && !(r.Result == 3 && r.Target == 0) {
			a.playSkillSound(r.Source, r.ID, r.Level, false)
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:90</summary>

[Source branch](../../internal/app/combat_animation.go#L90)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		r := a.state.LastSkill
		if r.Source == a.state.SelfID && a.state.Self.Mounted {
			return
		}
		if r.Source == a.state.SelfID && r.Result <= 4 && !(r.Result == 3 && r.Target == 0) {
			a.confirmSkillStop(r.Target)
		}
		if prediction, current := a.takeInstantPrediction(r); prediction != nil {
			if current {
				v.requestedSkill = nil
				if r.Result > 4 || r.Result == 3 && r.Target == 0 {
					v.releaseSkillAction()
				}
			}
			return
		}
		predicted := a.matchingRequestedSkill(r)
		if r.Source == a.state.SelfID && v.requestedSkill != nil && !predicted {
			// An older area/multi-hit reply cannot replace a newer predicted combo.
			return
		}
		if r.Source == a.state.SelfID {
			v.requestedSkill = nil
		}
		if predicted {
			if r.Result > 4 || r.Result == 3 && r.Target == 0 {
				a.wv.releaseSkillAction()
			} else {
				return
			}
		}
		if actor := a.playerActor(r.Source); actor != nil {
			actor.CancelCast()
		}
		if r.Result > 4 || r.Result == 3 && r.Target == 0 {
			return
		}
		if actor := a.playerActor(r.Source); actor != nil {
			a.loadSkills()
			d, ok := a.skillDefs[sdata.SkillKey{ID: r.ID, Level: r.Level}]
			if !ok {
				return
			}
			if r.ID == 56 && v.dashes[r.Source].Source != 0 {
				return
			}
			weapon := a.playerWeapon(r.Source)
			a.faceSkillTarget(r.Source, r.Target)
			a.attackVariant++
			actor.PlaySkillAction(r.ID, scene.SkillAction(d.Animation, d.Attack, d.Effect, weapon, a.attackVariant))
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:55</summary>

[Source branch](../../internal/app/skill_effects.go#L55)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		a.stopCastEffects(a.state.LastSkill.Source)
		a.startSkillResultEffects(a.state.LastSkill)
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:31</summary>

[Source branch](../../internal/app/skill_feedback.go#L31)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.Result > 3 || r.Target == 0 {
			return
		}
		source, target, value = r.Source, r.Target, r.HP
		critical = r.Result == 1
		visible := source == a.state.SelfID || target == a.state.SelfID || target == a.state.Target
		if visible && r.Result < 3 {
			a.showDrainRecovery(r.Source, r.HealedHP, r.HealedSP, r.HealedMP, critical)
		}
		d, ok := a.skillDefinition(r.ID, r.Level)
		if a.wv != nil && ok {
			secondary := op == proto.SkillPartyMember || op == proto.SkillMobOther
			if a.queuePhysicalSkill(r, d, secondary) || a.deliverMeleeSkillHit(r, d, secondary) {
				return
			}
			if d.Effect == 1 || d.Effect == 3 || d.Effect == 5 {
				a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
			}
		}
		a.playEntitySound(r.Target, skillHitSound(r))
		if r.Result == 3 {
			label = lblMiss
		} else if ok && d.Effect == 2 {
			label = lblHealing
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:234</summary>

[Source branch](../../internal/app/system_chat.go#L234)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := s.LastSkill
		if r.Source != s.SelfID && r.Target != s.SelfID {
			return
		}
		if r.Result == 4 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1100, map[string]string{"s": skillName(r.ID, r.Level)})
			}
			return
		}
		if r.Result > 3 {
			switch r.Result {
			case 5:
				a.systemMessage(1, 233, nil)
			case 11:
				a.systemMessage(1, 317, nil)
			}
			return
		}
		level := r.Level
		if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
		def, _ := a.skillDefinition(r.ID, level)
		name := def.Name
		target := a.chatEntityName(r.Target)
		if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
		if r.Result == 3 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1108, map[string]string{"s": name, "t": target})
			} else {
				a.systemMessage(1, 1306, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
			}
			return
		}
		id := 1101
		if r.Result == 1 {
			id = 1102
		}
		if def.Effect == 2 {
			id = 1104
			if r.Target == s.SelfID {
				id = 1103
			}
		}
		style := uint8(0)
		if r.Source != s.SelfID {
			style = 1
			id = 1301
			if r.Result == 1 {
				id = 1302
			}
			if def.Effect == 2 {
				id = 1303
				style = 4
			}
		}
		if r.HP == 0 && r.MP == 0 && r.SP == 0 {
			notice := 1106
			if r.Source != s.SelfID {
				notice = 1305
			}
			a.systemMessage(style, notice, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source)})
			return
		}
		for poolIndex, amount := range []uint16{r.HP, r.MP, r.SP} {
			if amount > 0 {
				a.combatMessage(style, id, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(amount)), "hp": a.combatPoolLabel(poolIndex, def.Effect != 2)})
			}
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:261</summary>

[Source branch](../../internal/app/system_chat.go#L261)

```go
if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
```

</details>

## Opcode 0513

**`0x0513` — SkillPartyMember**

Reports a skill applied to a party member.

Declarations: [packet.SkillPartyMember](../../server/internal/packet/packet.go#L151), [proto.SkillPartyMember](../../internal/proto/opcodes.go#L136).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildSkillUseResult (server/internal/world/skillcast.go)](../../server/internal/world/skillcast.go#L121)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L948), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L60), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L31), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L234)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSkillUseResult — server/internal/world/skillcast.go</summary>

[Source definition](../../server/internal/world/skillcast.go#L121)

**Field operations in source order** — `w.U8(result)` → `w.U32(sender)` → `w.U32(target)` → `w.U16(skillID)` → `w.U8(level)` → `w.U16(hp)` → `w.U16(sp)` → `w.U16(mp)`.

```go
func buildSkillUseResult(op packet.Opcode, result uint8, sender, target uint32, skillID uint16, level uint8, hp, sp, mp uint16) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(sender)
	w.U32(target)
	w.U16(skillID)
	w.U8(level)
	w.U16(hp)
	w.U16(sp)
	w.U16(mp)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSkillResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L123)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillResult(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	if Op(p) == MobSkillUse || Op(p) == MobSkillDrain {
		m.AttackSlot = r.U8()
	}
	m.ID, m.Level = r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if Op(p) == SkillUserDrain || Op(p) == SkillMobDrain || Op(p) == MobSkillDrain {
		m.HealedHP, m.HealedSP, m.HealedMP = r.U16(), r.U16(), r.U16()
	}
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill result: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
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

<details><summary>Apply — internal/game/state.go:948</summary>

[Source branch](../../internal/game/state.go#L948)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		result, err := proto.DecodeSkillResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkill = result
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:60</summary>

[Source branch](../../internal/app/skill_effects.go#L60)

```go
case proto.SkillPartyMember, proto.SkillMobOther:
		a.startSkillSecondaryEffect(a.state.LastSkill)
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:31</summary>

[Source branch](../../internal/app/skill_feedback.go#L31)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.Result > 3 || r.Target == 0 {
			return
		}
		source, target, value = r.Source, r.Target, r.HP
		critical = r.Result == 1
		visible := source == a.state.SelfID || target == a.state.SelfID || target == a.state.Target
		if visible && r.Result < 3 {
			a.showDrainRecovery(r.Source, r.HealedHP, r.HealedSP, r.HealedMP, critical)
		}
		d, ok := a.skillDefinition(r.ID, r.Level)
		if a.wv != nil && ok {
			secondary := op == proto.SkillPartyMember || op == proto.SkillMobOther
			if a.queuePhysicalSkill(r, d, secondary) || a.deliverMeleeSkillHit(r, d, secondary) {
				return
			}
			if d.Effect == 1 || d.Effect == 3 || d.Effect == 5 {
				a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
			}
		}
		a.playEntitySound(r.Target, skillHitSound(r))
		if r.Result == 3 {
			label = lblMiss
		} else if ok && d.Effect == 2 {
			label = lblHealing
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:234</summary>

[Source branch](../../internal/app/system_chat.go#L234)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := s.LastSkill
		if r.Source != s.SelfID && r.Target != s.SelfID {
			return
		}
		if r.Result == 4 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1100, map[string]string{"s": skillName(r.ID, r.Level)})
			}
			return
		}
		if r.Result > 3 {
			switch r.Result {
			case 5:
				a.systemMessage(1, 233, nil)
			case 11:
				a.systemMessage(1, 317, nil)
			}
			return
		}
		level := r.Level
		if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
		def, _ := a.skillDefinition(r.ID, level)
		name := def.Name
		target := a.chatEntityName(r.Target)
		if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
		if r.Result == 3 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1108, map[string]string{"s": name, "t": target})
			} else {
				a.systemMessage(1, 1306, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
			}
			return
		}
		id := 1101
		if r.Result == 1 {
			id = 1102
		}
		if def.Effect == 2 {
			id = 1104
			if r.Target == s.SelfID {
				id = 1103
			}
		}
		style := uint8(0)
		if r.Source != s.SelfID {
			style = 1
			id = 1301
			if r.Result == 1 {
				id = 1302
			}
			if def.Effect == 2 {
				id = 1303
				style = 4
			}
		}
		if r.HP == 0 && r.MP == 0 && r.SP == 0 {
			notice := 1106
			if r.Source != s.SelfID {
				notice = 1305
			}
			a.systemMessage(style, notice, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source)})
			return
		}
		for poolIndex, amount := range []uint16{r.HP, r.MP, r.SP} {
			if amount > 0 {
				a.combatMessage(style, id, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(amount)), "hp": a.combatPoolLabel(poolIndex, def.Effect != 2)})
			}
		}
```

</details>

## Opcode 0514

**`0x0514` — SkillUserExtraDamage**

Reports extra skill damage involving a player target.

Declarations: [proto.SkillUserExtraDamage](../../internal/proto/opcodes.go#L137).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildUserSkillExtra (server/internal/world/pvpskill.go)](../../server/internal/world/pvpskill.go#L325)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L954), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L58), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L313)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildUserSkillExtra — server/internal/world/pvpskill.go</summary>

[Source definition](../../server/internal/world/pvpskill.go#L325)

**Field operations in source order** — `w.U32(caster)` → `w.U32(target)` → `w.U16(skillID)` → `w.U8(level)` → `w.U16(uint16(v))`.

```go
func buildUserSkillExtra(caster, target uint32, skillID uint16, level uint8, add [3]uint32) []byte {
	w := packet.New(opUserSkillExtra)
	w.U32(caster)
	w.U32(target)
	w.U16(skillID)
	w.U8(level)
	for _, v := range add {
		w.U16(uint16(v))
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSkillExtra — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L145)

**Field operations in source order** — `r.U32()` → `r.U32()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillExtra(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Source, m.Target, m.ID, m.Level = r.U32(), r.U32(), r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if err = r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill extra: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:954</summary>

[Source branch](../../internal/game/state.go#L954)

```go
case proto.SkillUserExtraDamage, proto.SkillExtraDamage:
		result, err := proto.DecodeSkillExtra(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkillExtra = result
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:58</summary>

[Source branch](../../internal/app/skill_feedback.go#L58)

```go
case proto.SkillUserExtraDamage, proto.SkillExtraDamage:
		r := a.state.LastSkillExtra
		source, target, value = r.Source, r.Target, r.HP
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:313</summary>

[Source branch](../../internal/app/system_chat.go#L313)

```go
case proto.SkillUserExtraDamage, proto.SkillExtraDamage:
		a.extraDamageSystemChat()
```

</details>

## Opcode 0515

**`0x0515` — SkillUserReflectedDamage**

Reports reflected skill damage involving a player target.

Declarations: [proto.SkillUserReflectedDamage](../../internal/proto/opcodes.go#L138).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [applyUserHit (server/internal/world/pvp.go)](../../server/internal/world/pvp.go#L189)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L960), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L61)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>applyUserHit — server/internal/world/pvp.go</summary>

[Source definition](../../server/internal/world/pvp.go#L189)

**Field operations in source order** — `w.U32(h.AttackerID)` → `w.U32(ch.ID)` → `w.U16(uint16(min(v, 65535)))`.

```go
func (s *Session) applyUserHit(h pendingUserHit) bool {
	if h.Execute {
		return s.applyExecute(h)
	}
	if s.invulnerable() {
		return false
	}
	ch := s.char
	if ch == nil || s.safeZoneProtection().protects(s.faction) {
		return false
	}
	stats := s.stats()
	if stats.CurrentHP == 0 {
		return false
	}
	s.lastCombatAt = time.Now()
	if h.GemAttack {
		s.applyGemAttack(h.AttackerID)
		return false
	}
	if h.Trap && h.Skill != nil {
		return s.applyTrapHit(h)
	}
	if h.Fixed && h.Skill != nil {
		return s.applyFixedHit(h)
	}
	if h.Skill != nil {
		return s.applyUserSkillHit(h, stats)
	}
	attacker := FindPlayerByID(h.AttackerID)
	if h.Reflected {
		killed := s.takeUserSkillDamage(h.AttackerID, h.Damage)
		w := packet.New(0x0515)
		w.U32(h.AttackerID) // the mirror's owner
		w.U32(ch.ID)
		for _, v := range h.Damage {
			w.U16(uint16(min(v, 65535)))
		}
		sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius, w.MustFinish(), "0x0515 mirrored hit")
		s.afterUserDamage(h.AttackerID, killed)
		return killed
	}
	s.cancelMove() // StatusCastingStop on the target
	if s.blocksAttack(h.Kind) || !userHits(&h.Stats, &stats, h.Kind) {
		sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius,
			buildCharacterUserAttack(h.AttackerID, ch.ID, attackResultMiss, 0), "0x0502 user attack (miss)")
		return false
	}
	duelHitBy(s.player, h.AttackerID) // PvPChkLeaveByAttack
	mirrored := s.reflects(h.Kind, nil)
	value, crit := userDamage(&h.Stats, &stats, h.Kind)
	damage := uint32(max(value, 0))
	if stats.Absorption > 0 {
		damage = max(satSub(damage, stats.Absorption), 1)
	}
	code := uint8(attackSuccessNormal)
	if crit {
		code = attackResultCritical
	}
	killed, shown := false, damage
	if mirrored {
		shown = 0
	} else {
		killed = s.takeUserDamage(h.AttackerID, damage)
		shown = s.assisted[0]
	}
	sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius,
		buildCharacterUserAttack(h.AttackerID, ch.ID, code, uint16(min(shown, 65535))), "0x0502 user attack")
	if mirrored && attacker != nil {
		attacker.QueueUserHit(pendingUserHit{AttackerID: ch.ID, Reflected: true, Damage: [3]uint32{damage, 0, 0}})
	}
	s.log.Printf("GX Server World user attack attacker_id=%d target_id=%d kind=%d damage=%d crit=%t mirrored=%t killed=%t",
		h.AttackerID, ch.ID, h.Kind, damage, crit, mirrored, killed)
	s.afterUserDamage(h.AttackerID, killed)
	if !killed {
		s.itemOptionsAfterUserHit(h)
	}
	return killed
}
```

</details>

<details><summary>DecodeReflectedDamage — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L164)

**Field operations in source order** — `r.U32()` → `r.U32()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeReflectedDamage(p []byte) (m ReflectedDamage, err error) {
	r := NewReader(p)
	m.Source, m.Target = r.U32(), r.U32()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if err = r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("reflected damage: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type ReflectedDamage struct {
	Source, Target uint32
	HP, SP, MP     uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:960</summary>

[Source branch](../../internal/game/state.go#L960)

```go
case proto.SkillUserReflectedDamage, proto.SkillMobReflectedDamage:
		result, err := proto.DecodeReflectedDamage(p)
		if err != nil {
			return fail(err)
		}
		s.LastReflectedDamage = result
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:61</summary>

[Source branch](../../internal/app/skill_feedback.go#L61)

```go
case proto.SkillUserReflectedDamage, proto.SkillMobReflectedDamage:
		r := a.state.LastReflectedDamage
		source, target, value = r.Source, r.Target, r.HP
		label = lblReflected
```

</details>

## Opcode 0517

**`0x0517` — SkillUse**

Requests a targeted skill and broadcasts the outcome with target and combat data.

Declarations: [packet.SkillUse](../../server/internal/packet/packet.go#L199), [proto.SkillUse](../../internal/proto/opcodes.go#L185).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L22), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L272)

**S→C serializers:** [buildSkillUseResult (server/internal/world/skillcast.go)](../../server/internal/world/skillcast.go#L121)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L948), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L143), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L90), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L55), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L31), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L234), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L261)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSkillUseResult — server/internal/world/skillcast.go</summary>

[Source definition](../../server/internal/world/skillcast.go#L121)

**Field operations in source order** — `w.U8(result)` → `w.U32(sender)` → `w.U32(target)` → `w.U16(skillID)` → `w.U8(level)` → `w.U16(hp)` → `w.U16(sp)` → `w.U16(mp)`.

```go
func buildSkillUseResult(op packet.Opcode, result uint8, sender, target uint32, skillID uint16, level uint8, hp, sp, mp uint16) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(sender)
	w.U32(target)
	w.U16(skillID)
	w.U8(level)
	w.U16(hp)
	w.U16(sp)
	w.U16(mp)
	return w.MustFinish()
}
```

</details>

<details><summary>UseSkillPacket — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L89)

**Field operations in source order** — `w.U8(number)` → `w.U32(target)`.

```go
func UseSkillPacket(number uint8, target uint32, userTarget bool) []byte {
	op := SkillUse
	if userTarget {
		op = SkillUseNoTarget
	}
	w := NewWriter(op)
	w.U8(number)
	w.U32(target)
	return w.Bytes()
}
```

</details>

<details><summary>Preview — internal/app/preview.go</summary>

[Source definition](../../internal/app/preview.go#L33)

```go
func (a *App) Preview(name string) error {
	menuPages := map[string]ui.MenuPage{"world-options": ui.MenuMain, "world-graphics": ui.MenuGraphics, "world-sound": ui.MenuSound, "world-user-options": ui.MenuUser, "world-hotkeys": ui.MenuKeys, "world-extra-hotkeys": ui.MenuExtraKeys}
	if page, ok := menuPages[name]; ok {
		if err := a.Preview("world-inventory"); err != nil {
			return err
		}
		a.inventory.open = false
		a.openGameMenu()
		if page == ui.MenuGraphics && a.cfg.ParityCapture {
			a.gameMenu.SetDisplayModes([]platform.DisplayMode{{Width: 1024, Height: 768}, {Width: 1280, Height: 720}})
		}
		a.gameMenu.Open(page)
		return nil
	}
	if name == "world-guild-manage" {
		if err := a.Preview("world-guild-directory"); err != nil {
			return err
		}
		a.state.Guild.ID, a.state.Guild.Name, a.state.Guild.Rank = 1, "Guardians", 1
		return nil
	}
	if name == "world-guild-bank" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Entities[42] = &game.Entity{ID: 42, Kind: game.KindNpc, NpcType: 6, TypeID: 1}
		a.shop.npcID, a.bank.npcID = 42, 42
		a.state.Guild.ID, a.state.Guild.Rank = 1, 1
		a.state.Guild.Bank = map[uint8]proto.InventoryItem{0: {Bag: proto.GuildBankBag, Slot: 0, Type: 25, TypeID: 4, Count: 5}}
		a.bank.guild = true
		return nil
	}
	if name == "world-guild-create" {
		if err := a.Preview("world-guild-directory"); err != nil {
			return err
		}
		a.guildCreateUI.Open()
		a.guildCreateUI.Name.Text = "Guardians"
		a.guildCreateUI.Remark.Text = "Explorers and friends."
		return nil
	}
	if name == "world-guild-directory" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Entities[42] = &game.Entity{ID: 42, Kind: game.KindNpc, NpcType: 11}
		a.shop.npcID = 42
		a.state.Guild.DirectoryReady = true
		a.state.Guild.Directory = map[uint32]proto.GuildInfo{
			1: {ID: 1, Name: "Guardians", Master: "Master", Points: 1250, Remark: "Explorers and friends."},
			2: {ID: 2, Name: "Rangers", Master: "Archer", Points: 700, Remark: "Welcome to the guild."},
		}
		a.guild.directoryDirty, a.guild.directorySelected = true, 1
		return nil
	}
	if name == "world-guild-waiting" {
		if err := a.Preview("world-guild"); err != nil {
			return err
		}
		a.state.Guild.Applicants = map[uint32]proto.GuildCandidate{
			11: {ID: 11, Name: "Candidate", Level: 24, Class: 2},
			12: {ID: 12, Name: "Newcomer", Level: 15, Class: 4},
		}
		a.guild.waiting, a.guild.rosterDirty, a.guild.selected = true, true, 11
		return nil
	}
	if name == "world-guild-notice" {
		if err := a.Preview("world-guild"); err != nil {
			return err
		}
		a.state.Guild.Etin, a.state.Guild.EtinKnown = 1234, true
		a.guildCreateUI.OpenNotice(a.state.Guild.Name, "Explorers and friends.")
		return nil
	}
	if name == "world-guild" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Guild.ID, a.state.Guild.Name, a.state.Guild.Rank = 42, "Guardians", 1
		a.state.Guild.Members = map[uint32]proto.GuildMember{
			1: {ID: 1, Name: "Master", Rank: 1, Level: 60, Class: 0, Online: true},
			2: {ID: 2, Name: "Ally", Rank: 2, Level: 45, Class: 4, Online: true},
			3: {ID: 3, Name: "Friend", Rank: 9, Level: 20, Class: 5},
		}
		a.guild.open, a.guild.rosterDirty = true, true
		a.guild.selected = 3
		return nil
	}
	if name == "world-duel" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Duel.Phase, a.state.Duel.Opponent = game.DuelWager, 42
		a.state.Duel.OwnMoney, a.state.Duel.OtherMoney = 1234, 5678
		a.state.Duel.Own[0].Item = proto.ExchangeItem{Type: 25, TypeID: 4, Count: 3}
		a.state.Duel.Other[1] = proto.ExchangeItem{Type: 25, TypeID: 4, Count: 5}
		return nil
	}
	if name == "world-player-context" {
		if err := a.Preview("world-party"); err != nil {
			return err
		}
		a.playerContext = playerContext{id: 2, x: 260, y: 100, held: -1, open: true}
		return nil
	}
	if name == "world-exchange" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Exchange.Active, a.state.Exchange.PartnerID = true, 42
		a.state.Exchange.OwnMoney, a.state.Exchange.OtherMoney = 1234, 5678
		a.state.Exchange.Own[0].Item = proto.ExchangeItem{Type: 25, TypeID: 4, Count: 3}
		a.state.Exchange.Other[1] = proto.ExchangeItem{Type: 25, TypeID: 4, Count: 5}
		return nil
	}
	if name == "world-npcquest" || name == "world-npcquest-detail" || name == "world-npcquest-reward" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		if err := a.loadQuests(); err != nil {
			return err
		}
		a.state.Entities[42] = &game.Entity{ID: 42, Kind: game.KindNpc, NpcType: 8, TypeID: 83}
		a.shop.npcID = 42
		a.npcQuest = npcQuestView{npc: 42}
		if name == "world-npcquest-detail" {
			a.npcQuest.selected = 1
		}
		if name == "world-npcquest-reward" {
			a.state.Entities[42].TypeID = 53
			a.state.Quests = map[uint16]proto.ActiveQuest{226: {ID: 226, Counters: [3]uint8{5}}}
			a.state.QuestChoosing, a.state.QuestChoice = true, 226
			a.npcQuest.selected, a.npcQuest.ending = 226, true
			a.npcQuestUI.RewardSelected = 1
		}
		return nil
	}
	if name == "world-quest" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		if err := a.loadQuests(); err != nil {
			return err
		}
		a.state.Quests = map[uint16]proto.ActiveQuest{1: {ID: 1, Counters: [3]uint8{2, 0, 0}}}
		a.questLog = questLogView{open: true, selected: 1}
		return nil
	}
	if name == "world-recording" || name == "world-recording-next" {
		a.state = game.New()
		a.state.Phase = game.PhaseInWorld
		a.state.MapID, a.state.SelfID = 19, 1
		a.state.Self.X, a.state.Self.Z = 1703, 1632
		a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "Recording reference", Race: 0, Class: 5, Gender: 0, Height: 2, Face: 1, Hair: 1}
		a.screen = screenWorld
		a.enterWorld()
		if a.wv.world == nil {
			return fmt.Errorf("recording map 19 missing")
		}
		appearance := scene.Appearance{Race: 0, Job: 5, Gender: 0, Height: 2, Face: 1, Hair: 1, Helmet: -1, Upper: 20, Lower: 20, Hand: 20, Foot: 20}
		actor, err := a.buildWorldCharacter(appearance, "000_normal")
		if err != nil {
			return err
		}
		a.wv.self, a.wv.selfAppearance = actor, appearance
		a.wv.facing = render.V3{0, 0, -1}
		a.wv.eye = a.wv.pos.Add(render.V3{0, 1.5, -4})
		if name == "world-recording-next" {
			actor.Time = 1.0 / 60
		}
		return nil
	}
	if name == "world-fog" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		v := a.wv
		v.pos = render.V3{1024, v.world.Height(1024, 1024), 1024}
		v.eye = v.pos.Add(render.V3{0, 90, -180})
		return nil
	}
	if name == "world-party" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.state.Pools = proto.Pools{HP: 250, MP: 50, SP: 100}
		a.state.Details.MaxHP, a.state.Details.MaxMP, a.state.Details.MaxSP = 300, 100, 150
		slot := a.state.Slots[0]
		slot.Name, slot.Level = "Fighter", 4
		a.state.Slots[0] = slot
		a.state.Party.Leader = 1
		for i, name := range []string{"Fighter", "Defender", "Ranger", "Archer", "Mage", "Priest"} {
			a.state.Party.Members = append(a.state.Party.Members, proto.PartyMember{ID: uint32(i + 1), Name: name, Level: uint16(4 + i), Class: uint8(i), HP: 150, MaxHP: 300, MP: 50, MaxMP: 100, SP: 100, MaxSP: 150})
		}
		return nil
	}
	if name == "world-shadow" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		a.wv.eye = a.wv.pos.Add(render.V3{3, 7, -7})
		a.wv.snapRenderedCamera()
		return nil
	}
	if name == "world-water" || name == "world-water-next" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		v := a.wv
		v.place(render.V3{1100, v.world.Height(1100, 420), 420})
		v.eye = v.pos.Add(render.V3{0, 25, -20})
		v.snapRenderedCamera()
		if name == "world-water-next" {
			v.world.Update(.12)
		}
		return nil
	}
	if name == "world-map" || name == "world-map-zoom" {
		if err := a.Preview("world-stream"); err != nil {
			return err
		}
		v := a.mapState()
		v.full = true
		if name == "world-map-zoom" {
			v.zoom, v.u, v.v = 2, .35, .8
		}
		return nil
	}
	if name == "chars-delete" || name == "chars-restore" || name == "create-error" {
		base := "chars"
		if name == "create-error" {
			base = "create"
		}
		if err := a.Preview(base); err != nil {
			return err
		}
		if name == "create-error" {
			a.create.Name.Text = "ExistingHero"
			a.accountMessage.Open(a.tr(5046), false)
		} else {
			ch := a.state.Slots[0]
			ch.PendingDelete = name == "chars-restore"
			a.state.Slots[0] = ch
			a.chars.SetChars(a.state.Slots)
			a.confirmCharacterRemoval(ch)
		}
		return nil
	}
	if name == "create-face" || name == "create-fury-face" || name == "chars-face" || name == "chars-turned" || name == "create-turned" {
		base := name[:strings.LastIndex(name, "-")]
		if err := a.Preview(base); err != nil {
			return err
		}
		nav := &a.chars.Navigation
		if a.creating {
			nav = &a.create.Navigation
		}
		nav.Face = strings.HasSuffix(name, "-face")
		if !nav.Face {
			nav.Angle = .8
		}
		if !a.creating {
			if actor := a.selectActor(a.selectWorld(false)); actor != nil {
				actor.ReleaseAction()
				actor.SetClip("000_normal")
			}
		}
		return nil
	}
	if name == "create-fury" || name == "create-elf" {
		if err := a.Preview("create"); err != nil {
			return err
		}
		if name == "create-fury" {
			a.create.Open(0, 1)
		} else {
			a.create.Draft.Race, a.create.Draft.Class, a.create.Draft.Gender = 1, 4, 1
		}
		return nil
	}

	if name == "world-shop-quantity" {
		if err := a.Preview("world-shop-inventory"); err != nil {
			return err
		}
		a.shop.quantity = &tradeQuantity{npcID: 11, buy: true}
		a.quantityUI.Open(700, 400, 1024, 768, 20)
		return nil
	}

	if name == "world-shop-drag" {
		if err := a.Preview("world-shop-inventory"); err != nil {
			return err
		}
		a.inventory.selected = false
		a.shop.dragging = true
		a.lastMouseX, a.lastMouseY = 900, 420
		return nil
	}

	switch name {
	case "world-stream", "world-eager", "world-stream-seam", "world-eager-seam":
		a.state = game.New()
		a.state.Phase = game.PhaseInWorld
		a.state.MapID, a.state.SelfID = 1, 1
		a.state.Self.X, a.state.Self.Y, a.state.Self.Z = 583.05, 78.56, 1767.63
		a.state.Slots[0] = proto.CharacterSlot{ID: 1, Race: 0, Class: 0, Height: 2}
		if strings.HasSuffix(name, "-seam") {
			a.state.Self.X, a.state.Self.Z = 1024, 1024
		}
		a.screen = screenWorld
		a.enterWorld()
		if strings.HasPrefix(name, "world-eager") && a.loadMap == nil {
			a.wv.world.Close()
			var err error
			a.wv.world, err = scene.LoadField(a.assets, "1")
			if err != nil {
				return err
			}
		}
	case "faction":
		a.state = game.New()
		a.state.Phase = game.PhaseFaction
		a.screen = screenCharacters
		a.factionUI.Reset()
	case "login":
		a.login.ID.Text, a.login.Password.Text = "admin1", "secret"
	case "login-settled":
		a.login.ID.Text, a.login.Password.Text = "admin1", "secret"
		if ls := a.loginBackdrop(); ls != nil {
			ls.Camera.Skip()
		}
	case "servers":
		a.servers.Servers = []proto.Server{
			{ID: 1, Name: "Rapture", Users: 10, Capacity: 100},
			{ID: 2, Name: "Busy", Users: 50, Capacity: 100},
			{ID: 3, Name: "Normal", Users: 40, Capacity: 100},
			{ID: 4, Name: "Full", Users: 90, Capacity: 100},
			{ID: 5, Name: "Closed", Status: 2},
		}
		a.servers.Selected = 0
		a.screen = screenServers
	case "world-players", "world-mobs", "world-inventory", "world-skills", "world-shop", "world-death", "world-equipment", "world-hud", "world-chat", "world-status", "world-status-expanded", "world-cast", "world-effect", "world-mesh", "world-projectile", "world-impact", "world-direct-impact", "world-self-effect", "world-shop-inventory", "world-appearance":
		a.state = game.New()
		a.state.Phase = game.PhaseInWorld
		a.state.SelfID = 1
		a.screen = screenWorld
		a.wv = &worldView{world: a.selectWorld(false), pos: selectActorPos, facing: render.V3{0, 0, 1}, eye: selectActorPos.Add(render.V3{0, 2, -7})}
		if name == "world-status" || name == "world-status-expanded" {
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "Status preview", Level: 4, Class: 0, Str: 24, Dex: 17, Rec: 19, Int: 8, Wis: 11, Luc: 13}
			a.state.Details = proto.Details{StatPoint: 12, SkillPoint: 5, MaxHP: 1234, MaxMP: 567, MaxSP: 890, Exp: 250, NextExp: 1000}
			a.state.Pools = proto.Pools{HP: 1234, MP: 567, SP: 890}
			a.state.Stats = proto.AdditionalStats{MinAttack: 123, MaxAttack: 145, MinMagic: 20, MaxMagic: 25, Defense: 60, Resistance: 30}
			a.state.StatsKnown = true
			a.status.open = true
			a.statusUI.Expanded = name == "world-status-expanded"
			if a.statusUI.Expanded {
				a.statusUI.Draft = proto.StatPoints{2, 1, 0, 0, 0, 0}
			}
		}
		if name == "world-chat" {
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "Chat preview", Level: 4}
			a.state.Chat = append(a.state.Chat, game.ChatLine{Text: "System message preview."})
			for i := 1; i <= 12; i++ {
				a.state.Chat = append(a.state.Chat, game.ChatLine{Op: proto.ChatNormal, Sender: "Player2", Text: fmt.Sprintf("Message %d: the chat keeps a readable history.", i)})
			}
			a.state.Chat = append(a.state.Chat, game.ChatLine{Op: proto.ChatNormal, Sender: "Player3", Text: "A longer message wraps onto another line instead of disappearing outside the window."})
			a.chatOpen, a.chatInput.Text = true, "/party Ready to go?"
			a.chatUI.KeepCaretVisible = a.cfg.ParityCapture
		}
		for i := uint32(0); i < 2; i++ {
			a.state.Entities[i+2] = &game.Entity{Kind: game.KindUser, ID: i + 2, X: selectActorPos[0] + float32(i)*1.5, Y: selectActorPos[1], Z: selectActorPos[2], Shape: &proto.UserShape{ID: i + 2, Name: fmt.Sprintf("Player%d", i+2), Race: uint8(i), Gender: uint8(i), Class: 3 * uint8(i), Height: 2}}
		}
		if name == "world-mobs" || name == "world-inventory" || name == "world-skills" {
			a.state.Entities = map[uint32]*game.Entity{}
			a.state.Target = 12
			for i := uint32(1); i <= 3; i++ {
				a.state.Entities[i+10] = &game.Entity{Kind: game.KindMob, ID: i + 10, TypeID: uint16(i), X: selectActorPos[0] + float32(i-2)*2, Y: selectActorPos[1], Z: selectActorPos[2]}
			}
		}
		if name == "world-appearance" {
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "Preview", Level: 40, Race: 1, Gender: 1, Class: 2, Hair: 1, Face: 2, Height: 2}
			a.state.Inventory[[2]uint8{1, 0}] = proto.InventoryItem{Bag: 1, Slot: 0, Type: 25, TypeID: 7, Count: 1}
			a.items = map[sdata.ItemKey]*sdata.Item{{Type: 25, TypeID: 7}: {Special: 45}}
			a.openAppearanceEditor([2]uint8{1, 0})
		}
		if name == "world-hud" {
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Name: "HUD preview", Level: 4}
			a.state.Pools = proto.Pools{HP: 167, MP: 44, SP: 55}
			a.state.Details.MaxHP, a.state.Details.MaxMP, a.state.Details.MaxSP = 334, 88, 220
			a.state.Details.Exp, a.state.Details.PrevExp, a.state.Details.NextExp = 450, 300, 900
			a.state.Entities[11] = &game.Entity{Kind: game.KindMob, ID: 11, TypeID: 2009, HP: 75, HealthKnown: true, X: selectActorPos[0] + 2, Y: selectActorPos[1], Z: selectActorPos[2]}
			a.state.Target = 11
			a.state.Skills[1] = proto.LearnedSkill{ID: 30, Level: 1, Number: 1}
			a.skills.cooldowns = map[uint16]float64{30: a.clock + 5}
			a.state.Skills[2] = proto.LearnedSkill{ID: 3, Level: 1, Number: 2}
			a.state.Skills[3] = proto.LearnedSkill{ID: 42, Level: 1, Number: 3}
			a.state.Inventory[[2]uint8{1, 0}] = proto.InventoryItem{Bag: 1, Slot: 0, Type: 25, TypeID: 4, Count: 3}
			a.state.QuickSlots = []proto.QuickSlot{{Bar: 0, Slot: 0, Bag: 100, Number: 1}, {Bar: 0, Slot: 1, Bag: 100, Number: 2}, {Bar: 0, Slot: 2, Bag: 1, Number: 0}, {Bar: 0, Slot: 9, Bag: 100, Number: 3}}
		}
		if name == "world-cast" {
			sh := a.state.Entities[2].Shape
			sh.Class = 5
			sh.Name = "Casting Ice Arrow"
			delete(a.state.Entities, 3)
			a.prepareRemotePlayers()
			actor := a.playerActor(2)
			if actor == nil {
				return fmt.Errorf("%s: missing preview actor", name)
			}
			a.state.LastCast = proto.SkillCast{Source: 2, Target: 2, ID: 37, Level: 1}
			a.confirmedAnimation(proto.NewWriter(proto.SkillCastStarted).Bytes())
			a.confirmedEffects(proto.NewWriter(proto.SkillCastStarted).Bytes())
			if !actor.ActionActive() {
				return fmt.Errorf("cast preview: native ready action missing")
			}
		}
		if name == "world-projectile" || name == "world-impact" {
			sh := a.state.Entities[2].Shape
			sh.Class = 5
			sh.Name = "Ice Arrow"
			delete(a.state.Entities, 3)
			a.prepareRemotePlayers()
			if a.playerActor(2) == nil {
				return fmt.Errorf("%s: missing preview actor", name)
			}
			a.state.Entities[11] = &game.Entity{Kind: game.KindMob, ID: 11, TypeID: 2009, X: selectActorPos[0] + 3, Y: selectActorPos[1], Z: selectActorPos[2]}
			a.state.LastSkill = proto.SkillResult{Source: 2, Target: 11, ID: 37, Level: 1, HP: 57}
			packet := proto.NewWriter(proto.SkillUse).Bytes()
			a.confirmedAnimation(packet)
			a.confirmedEffects(packet)
			if len(a.wv.projectiles) != 1 {
				return fmt.Errorf("projectile preview: Ice Arrow did not launch")
			}
			if name == "world-projectile" {
				a.wv.projectiles[0].age = -.25
			}
		}
		if name == "world-direct-impact" || name == "world-self-effect" {
			sh := a.state.Entities[2].Shape
			sh.Name = "Double Damage"
			if name == "world-self-effect" {
				sh.Name = "Bash"
			}
			delete(a.state.Entities, 3)
			a.prepareRemotePlayers()
			if a.playerActor(2) == nil {
				return fmt.Errorf("%s: missing preview actor", name)
			}
			a.state.Entities[11] = &game.Entity{Kind: game.KindMob, ID: 11, TypeID: 2009, X: selectActorPos[0] + 3, Y: selectActorPos[1], Z: selectActorPos[2]}
			r := proto.SkillResult{Source: 2, Target: 11, ID: 57, Level: 1, HP: 57}
			if name == "world-self-effect" {
				r.ID, r.Target, r.HP = 30, 2, 0
			}
			a.state.LastSkill = r
			packet := proto.NewWriter(proto.SkillUse).Bytes()
			a.confirmedAnimation(packet)
			a.confirmedEffects(packet)
			if len(a.wv.impacts)+len(a.wv.impactCues) != 1 || len(a.wv.projectiles) != 0 {
				return fmt.Errorf("direct effect preview: skill %d did not create one target effect", r.ID)
			}
			if name == "world-direct-impact" && len(a.wv.impactCues) != 1 {
				return fmt.Errorf("direct effect preview: Double Damage did not wait for ALT contact")
			}
		}
		if name == "world-effect" || name == "world-mesh" {
			file := "Effect/CA_ice.EFT"
			if name == "world-mesh" {
				file = "Effect/EnergyBlackhole.EFT"
			}
			var err error
			a.wv.effect, err = scene.LoadEffect(a.assets, file, 0)
			if err != nil {
				return err
			}
			a.wv.effect.Origin = selectActorPos.Add(render.V3{0, 1, 0})
			if name == "world-mesh" {
				// EnergyBlackhole's animated mesh starts at t=1.5 seconds.
				for i := 0; i < 6; i++ {
					a.wv.effect.Update(.25)
				}
			}
			a.state.Entities = map[uint32]*game.Entity{}
		}
		if name == "world-inventory" || name == "world-shop-inventory" {
			a.inventory = inventoryView{open: true, bag: 1, selected: true, source: [2]uint8{1, 0}}
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Race: 0, Class: 0, Height: 2}
			a.state.InventoryReady = true
			a.state.Inventory[[2]uint8{0, 5}] = proto.InventoryItem{Bag: 0, Slot: 5, Type: 1, TypeID: 1, Count: 1}
			a.state.Inventory[[2]uint8{0, 6}] = proto.InventoryItem{Bag: 0, Slot: 6, Type: 19, TypeID: 1, Count: 1}
			a.state.Inventory[[2]uint8{1, 0}] = proto.InventoryItem{Bag: 1, Slot: 0, Type: 1, TypeID: 1, Count: 1}
			a.state.Inventory[[2]uint8{1, 1}] = proto.InventoryItem{Bag: 1, Slot: 1, Type: 25, TypeID: 4, Count: 3}
			a.state.Inventory[[2]uint8{1, 2}] = proto.InventoryItem{Bag: 1, Slot: 2, Type: 19, TypeID: 1, Count: 1}
		}
		if name == "world-skills" {
			a.skills.open = true
			a.state.Slots[0] = proto.CharacterSlot{ID: 1, Race: 0, Class: 0, Level: 1}
			a.state.Details.SkillPoint = 5
		}
		if name == "world-shop" || name == "world-shop-inventory" {
			a.state.Entities = map[uint32]*game.Entity{11: {Kind: game.KindNpc, ID: 11, NpcType: 1, TypeID: 1, X: selectActorPos[0], Y: selectActorPos[1], Z: selectActorPos[2]}}
			a.shop.npcID = 11
		}
		if name == "world-death" {
			a.state.Entities[2].Dead = true
			// Let the fall finish so the standing spirit appears next to the body.
			a.frameDT = .1
			for i := 0; i < 40; i++ {
				a.clock += .1
				a.prepareRemotePlayers()
			}
		}
		if name == "world-equipment" {
			a.wv.eye = selectActorPos.Add(render.V3{0, 2, 7})
			a.state.Entities[2].Shape.Class = 1
			a.state.Entities[2].Shape.Equipment[5] = [3]uint8{1, 1, 0}
			a.state.Entities[2].Shape.Equipment[6] = [3]uint8{19, 1, 0}
			a.state.Entities[3].Shape.Equipment[5] = [3]uint8{11, 1, 0}
		}
	case "create":
		a.state = game.New()
		a.state.Phase = game.PhaseCharSelect
		a.screen = screenCharacters
		a.create.Open(0, 0)
		a.creating = true
	case "chars":
		a.state = game.New()
		a.state.Phase = game.PhaseCharSelect
		a.state.Slots[0] = proto.CharacterSlot{Slot: 0, ID: 1, Name: "Interloper", Level: 60, Race: 0, Class: 0, MapID: 42, Hair: 1, Face: 1, Height: 2}
		a.state.Slots[1] = proto.CharacterSlot{Slot: 1, ID: 2, Name: "Valiant", Level: 60, Class: 1, MapID: 1}
		a.state.Slots[3] = proto.CharacterSlot{Slot: 3, ID: 4, Name: "Sylvan", Level: 12, Class: 4, MapID: 3}
		a.screen = screenCharacters
		a.chars.SetChars(a.state.Slots)
		a.world = nil
		return nil
	default:
		return fmt.Errorf("unknown preview %q", name)
	}
	return nil
}
```

</details>

<details><summary>DecodeSkillResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L123)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillResult(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	if Op(p) == MobSkillUse || Op(p) == MobSkillDrain {
		m.AttackSlot = r.U8()
	}
	m.ID, m.Level = r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if Op(p) == SkillUserDrain || Op(p) == SkillMobDrain || Op(p) == MobSkillDrain {
		m.HealedHP, m.HealedSP, m.HealedMP = r.U16(), r.U16(), r.U16()
	}
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill result: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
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

<details><summary>handleUseSkill — server/internal/world/skillcast.go</summary>

[Source definition](../../server/internal/world/skillcast.go#L171)

**Field operations in source order** — `packet.U32(p[3:])` → `packet.U32(p[3:])`.

```go
func (s *Session) handleUseSkill(op packet.Opcode, p []byte) {
	if len(p) < 7 || s.char == nil {
		return
	}
	s.cancelMove()
	ch := s.char
	number := p[2]
	if op == packet.SkillUseNoTarget && number == 0xff {
		id, _ := packet.U32(p[3:])
		s.cancelBuff(id)
		return
	}
	target, _ := packet.U32(p[3:])
	s.pendingSkill = nil
	s.cancelVehicleCast()
	if s.ridingVehicle() || s.cast != nil || s.cannotAct() || s.evolutionGrant != 0 {
		s.log.Printf("GX Server World rejected skill use (mounted, casting, stunned or asleep) character_id=%d", ch.ID)
		return
	}
	k, def, ok := s.knownSkill(number)
	if !ok {
		s.log.Printf("GX Server World rejected skill use: no skill in slot number=%d", number)
		return
	}
	s.beginSkill(op, k, def, target, 0, p)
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

<details><summary>dispatch — server/internal/world/dispatch.go:272</summary>

[Source branch](../../server/internal/world/dispatch.go#L272)

```go
case packet.SkillUse, packet.SkillUseNoTarget:
		s.handleUseSkill(op, p)
```

</details>

<details><summary>Apply — internal/game/state.go:948</summary>

[Source branch](../../internal/game/state.go#L948)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		result, err := proto.DecodeSkillResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkill = result
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:143</summary>

[Source branch](../../internal/app/audio.go#L143)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		r := a.state.LastSkill
		a.playSkillHealSound(r)
		if r.Result <= 4 && !(r.Result == 3 && r.Target == 0) {
			a.playSkillSound(r.Source, r.ID, r.Level, false)
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:90</summary>

[Source branch](../../internal/app/combat_animation.go#L90)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		r := a.state.LastSkill
		if r.Source == a.state.SelfID && a.state.Self.Mounted {
			return
		}
		if r.Source == a.state.SelfID && r.Result <= 4 && !(r.Result == 3 && r.Target == 0) {
			a.confirmSkillStop(r.Target)
		}
		if prediction, current := a.takeInstantPrediction(r); prediction != nil {
			if current {
				v.requestedSkill = nil
				if r.Result > 4 || r.Result == 3 && r.Target == 0 {
					v.releaseSkillAction()
				}
			}
			return
		}
		predicted := a.matchingRequestedSkill(r)
		if r.Source == a.state.SelfID && v.requestedSkill != nil && !predicted {
			// An older area/multi-hit reply cannot replace a newer predicted combo.
			return
		}
		if r.Source == a.state.SelfID {
			v.requestedSkill = nil
		}
		if predicted {
			if r.Result > 4 || r.Result == 3 && r.Target == 0 {
				a.wv.releaseSkillAction()
			} else {
				return
			}
		}
		if actor := a.playerActor(r.Source); actor != nil {
			actor.CancelCast()
		}
		if r.Result > 4 || r.Result == 3 && r.Target == 0 {
			return
		}
		if actor := a.playerActor(r.Source); actor != nil {
			a.loadSkills()
			d, ok := a.skillDefs[sdata.SkillKey{ID: r.ID, Level: r.Level}]
			if !ok {
				return
			}
			if r.ID == 56 && v.dashes[r.Source].Source != 0 {
				return
			}
			weapon := a.playerWeapon(r.Source)
			a.faceSkillTarget(r.Source, r.Target)
			a.attackVariant++
			actor.PlaySkillAction(r.ID, scene.SkillAction(d.Animation, d.Attack, d.Effect, weapon, a.attackVariant))
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:55</summary>

[Source branch](../../internal/app/skill_effects.go#L55)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		a.stopCastEffects(a.state.LastSkill.Source)
		a.startSkillResultEffects(a.state.LastSkill)
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:31</summary>

[Source branch](../../internal/app/skill_feedback.go#L31)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.Result > 3 || r.Target == 0 {
			return
		}
		source, target, value = r.Source, r.Target, r.HP
		critical = r.Result == 1
		visible := source == a.state.SelfID || target == a.state.SelfID || target == a.state.Target
		if visible && r.Result < 3 {
			a.showDrainRecovery(r.Source, r.HealedHP, r.HealedSP, r.HealedMP, critical)
		}
		d, ok := a.skillDefinition(r.ID, r.Level)
		if a.wv != nil && ok {
			secondary := op == proto.SkillPartyMember || op == proto.SkillMobOther
			if a.queuePhysicalSkill(r, d, secondary) || a.deliverMeleeSkillHit(r, d, secondary) {
				return
			}
			if d.Effect == 1 || d.Effect == 3 || d.Effect == 5 {
				a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
			}
		}
		a.playEntitySound(r.Target, skillHitSound(r))
		if r.Result == 3 {
			label = lblMiss
		} else if ok && d.Effect == 2 {
			label = lblHealing
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:234</summary>

[Source branch](../../internal/app/system_chat.go#L234)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := s.LastSkill
		if r.Source != s.SelfID && r.Target != s.SelfID {
			return
		}
		if r.Result == 4 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1100, map[string]string{"s": skillName(r.ID, r.Level)})
			}
			return
		}
		if r.Result > 3 {
			switch r.Result {
			case 5:
				a.systemMessage(1, 233, nil)
			case 11:
				a.systemMessage(1, 317, nil)
			}
			return
		}
		level := r.Level
		if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
		def, _ := a.skillDefinition(r.ID, level)
		name := def.Name
		target := a.chatEntityName(r.Target)
		if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
		if r.Result == 3 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1108, map[string]string{"s": name, "t": target})
			} else {
				a.systemMessage(1, 1306, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
			}
			return
		}
		id := 1101
		if r.Result == 1 {
			id = 1102
		}
		if def.Effect == 2 {
			id = 1104
			if r.Target == s.SelfID {
				id = 1103
			}
		}
		style := uint8(0)
		if r.Source != s.SelfID {
			style = 1
			id = 1301
			if r.Result == 1 {
				id = 1302
			}
			if def.Effect == 2 {
				id = 1303
				style = 4
			}
		}
		if r.HP == 0 && r.MP == 0 && r.SP == 0 {
			notice := 1106
			if r.Source != s.SelfID {
				notice = 1305
			}
			a.systemMessage(style, notice, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source)})
			return
		}
		for poolIndex, amount := range []uint16{r.HP, r.MP, r.SP} {
			if amount > 0 {
				a.combatMessage(style, id, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(amount)), "hp": a.combatPoolLabel(poolIndex, def.Effect != 2)})
			}
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:261</summary>

[Source branch](../../internal/app/system_chat.go#L261)

```go
if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
```

</details>

## Opcode 0518

**`0x0518` — SkillMobDrain**

Reports a skill drain involving a mob target.

Declarations: [proto.SkillMobDrain](../../internal/proto/opcodes.go#L139).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildDrainPacket (server/internal/world/skillattack.go)](../../server/internal/world/skillattack.go#L287)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L948), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L143), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L90), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L55), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L31), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L234), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L261)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildDrainPacket — server/internal/world/skillattack.go</summary>

[Source definition](../../server/internal/world/skillattack.go#L287)

**Field operations in source order** — `w.U8(result)` → `w.U32(sender)` → `w.U32(target)` → `w.U16(skillID)` → `w.U8(level)` → `w.U16(v)` → `w.U16(v)`.

```go
func buildDrainPacket(op packet.Opcode, result uint8, sender, target uint32, skillID uint16, level uint8, damage, healed [3]uint16) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(sender)
	w.U32(target)
	w.U16(skillID)
	w.U8(level)
	for _, v := range damage {
		w.U16(v)
	}
	for _, v := range healed {
		w.U16(v)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSkillResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L123)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillResult(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	if Op(p) == MobSkillUse || Op(p) == MobSkillDrain {
		m.AttackSlot = r.U8()
	}
	m.ID, m.Level = r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if Op(p) == SkillUserDrain || Op(p) == SkillMobDrain || Op(p) == MobSkillDrain {
		m.HealedHP, m.HealedSP, m.HealedMP = r.U16(), r.U16(), r.U16()
	}
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill result: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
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

<details><summary>Apply — internal/game/state.go:948</summary>

[Source branch](../../internal/game/state.go#L948)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		result, err := proto.DecodeSkillResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkill = result
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:143</summary>

[Source branch](../../internal/app/audio.go#L143)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		r := a.state.LastSkill
		a.playSkillHealSound(r)
		if r.Result <= 4 && !(r.Result == 3 && r.Target == 0) {
			a.playSkillSound(r.Source, r.ID, r.Level, false)
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:90</summary>

[Source branch](../../internal/app/combat_animation.go#L90)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		r := a.state.LastSkill
		if r.Source == a.state.SelfID && a.state.Self.Mounted {
			return
		}
		if r.Source == a.state.SelfID && r.Result <= 4 && !(r.Result == 3 && r.Target == 0) {
			a.confirmSkillStop(r.Target)
		}
		if prediction, current := a.takeInstantPrediction(r); prediction != nil {
			if current {
				v.requestedSkill = nil
				if r.Result > 4 || r.Result == 3 && r.Target == 0 {
					v.releaseSkillAction()
				}
			}
			return
		}
		predicted := a.matchingRequestedSkill(r)
		if r.Source == a.state.SelfID && v.requestedSkill != nil && !predicted {
			// An older area/multi-hit reply cannot replace a newer predicted combo.
			return
		}
		if r.Source == a.state.SelfID {
			v.requestedSkill = nil
		}
		if predicted {
			if r.Result > 4 || r.Result == 3 && r.Target == 0 {
				a.wv.releaseSkillAction()
			} else {
				return
			}
		}
		if actor := a.playerActor(r.Source); actor != nil {
			actor.CancelCast()
		}
		if r.Result > 4 || r.Result == 3 && r.Target == 0 {
			return
		}
		if actor := a.playerActor(r.Source); actor != nil {
			a.loadSkills()
			d, ok := a.skillDefs[sdata.SkillKey{ID: r.ID, Level: r.Level}]
			if !ok {
				return
			}
			if r.ID == 56 && v.dashes[r.Source].Source != 0 {
				return
			}
			weapon := a.playerWeapon(r.Source)
			a.faceSkillTarget(r.Source, r.Target)
			a.attackVariant++
			actor.PlaySkillAction(r.ID, scene.SkillAction(d.Animation, d.Attack, d.Effect, weapon, a.attackVariant))
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:55</summary>

[Source branch](../../internal/app/skill_effects.go#L55)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain:
		a.stopCastEffects(a.state.LastSkill.Source)
		a.startSkillResultEffects(a.state.LastSkill)
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:31</summary>

[Source branch](../../internal/app/skill_feedback.go#L31)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.Result > 3 || r.Target == 0 {
			return
		}
		source, target, value = r.Source, r.Target, r.HP
		critical = r.Result == 1
		visible := source == a.state.SelfID || target == a.state.SelfID || target == a.state.Target
		if visible && r.Result < 3 {
			a.showDrainRecovery(r.Source, r.HealedHP, r.HealedSP, r.HealedMP, critical)
		}
		d, ok := a.skillDefinition(r.ID, r.Level)
		if a.wv != nil && ok {
			secondary := op == proto.SkillPartyMember || op == proto.SkillMobOther
			if a.queuePhysicalSkill(r, d, secondary) || a.deliverMeleeSkillHit(r, d, secondary) {
				return
			}
			if d.Effect == 1 || d.Effect == 3 || d.Effect == 5 {
				a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
			}
		}
		a.playEntitySound(r.Target, skillHitSound(r))
		if r.Result == 3 {
			label = lblMiss
		} else if ok && d.Effect == 2 {
			label = lblHealing
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:234</summary>

[Source branch](../../internal/app/system_chat.go#L234)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := s.LastSkill
		if r.Source != s.SelfID && r.Target != s.SelfID {
			return
		}
		if r.Result == 4 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1100, map[string]string{"s": skillName(r.ID, r.Level)})
			}
			return
		}
		if r.Result > 3 {
			switch r.Result {
			case 5:
				a.systemMessage(1, 233, nil)
			case 11:
				a.systemMessage(1, 317, nil)
			}
			return
		}
		level := r.Level
		if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
		def, _ := a.skillDefinition(r.ID, level)
		name := def.Name
		target := a.chatEntityName(r.Target)
		if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
		if r.Result == 3 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1108, map[string]string{"s": name, "t": target})
			} else {
				a.systemMessage(1, 1306, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
			}
			return
		}
		id := 1101
		if r.Result == 1 {
			id = 1102
		}
		if def.Effect == 2 {
			id = 1104
			if r.Target == s.SelfID {
				id = 1103
			}
		}
		style := uint8(0)
		if r.Source != s.SelfID {
			style = 1
			id = 1301
			if r.Result == 1 {
				id = 1302
			}
			if def.Effect == 2 {
				id = 1303
				style = 4
			}
		}
		if r.HP == 0 && r.MP == 0 && r.SP == 0 {
			notice := 1106
			if r.Source != s.SelfID {
				notice = 1305
			}
			a.systemMessage(style, notice, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source)})
			return
		}
		for poolIndex, amount := range []uint16{r.HP, r.MP, r.SP} {
			if amount > 0 {
				a.combatMessage(style, id, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(amount)), "hp": a.combatPoolLabel(poolIndex, def.Effect != 2)})
			}
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:261</summary>

[Source branch](../../internal/app/system_chat.go#L261)

```go
if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
```

</details>

## Opcode 0519

**`0x0519` — SkillMobOther**

Reports a mob-target skill outcome in the alternate result form.

Declarations: [proto.SkillMobOther](../../internal/proto/opcodes.go#L140).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildSkillUseResult (server/internal/world/skillcast.go)](../../server/internal/world/skillcast.go#L121)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L948), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L60), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L31), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L234)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSkillUseResult — server/internal/world/skillcast.go</summary>

[Source definition](../../server/internal/world/skillcast.go#L121)

**Field operations in source order** — `w.U8(result)` → `w.U32(sender)` → `w.U32(target)` → `w.U16(skillID)` → `w.U8(level)` → `w.U16(hp)` → `w.U16(sp)` → `w.U16(mp)`.

```go
func buildSkillUseResult(op packet.Opcode, result uint8, sender, target uint32, skillID uint16, level uint8, hp, sp, mp uint16) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(sender)
	w.U32(target)
	w.U16(skillID)
	w.U8(level)
	w.U16(hp)
	w.U16(sp)
	w.U16(mp)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSkillResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L123)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillResult(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	if Op(p) == MobSkillUse || Op(p) == MobSkillDrain {
		m.AttackSlot = r.U8()
	}
	m.ID, m.Level = r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if Op(p) == SkillUserDrain || Op(p) == SkillMobDrain || Op(p) == MobSkillDrain {
		m.HealedHP, m.HealedSP, m.HealedMP = r.U16(), r.U16(), r.U16()
	}
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill result: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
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

<details><summary>Apply — internal/game/state.go:948</summary>

[Source branch](../../internal/game/state.go#L948)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		result, err := proto.DecodeSkillResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkill = result
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:60</summary>

[Source branch](../../internal/app/skill_effects.go#L60)

```go
case proto.SkillPartyMember, proto.SkillMobOther:
		a.startSkillSecondaryEffect(a.state.LastSkill)
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:31</summary>

[Source branch](../../internal/app/skill_feedback.go#L31)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.Result > 3 || r.Target == 0 {
			return
		}
		source, target, value = r.Source, r.Target, r.HP
		critical = r.Result == 1
		visible := source == a.state.SelfID || target == a.state.SelfID || target == a.state.Target
		if visible && r.Result < 3 {
			a.showDrainRecovery(r.Source, r.HealedHP, r.HealedSP, r.HealedMP, critical)
		}
		d, ok := a.skillDefinition(r.ID, r.Level)
		if a.wv != nil && ok {
			secondary := op == proto.SkillPartyMember || op == proto.SkillMobOther
			if a.queuePhysicalSkill(r, d, secondary) || a.deliverMeleeSkillHit(r, d, secondary) {
				return
			}
			if d.Effect == 1 || d.Effect == 3 || d.Effect == 5 {
				a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
			}
		}
		a.playEntitySound(r.Target, skillHitSound(r))
		if r.Result == 3 {
			label = lblMiss
		} else if ok && d.Effect == 2 {
			label = lblHealing
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:234</summary>

[Source branch](../../internal/app/system_chat.go#L234)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := s.LastSkill
		if r.Source != s.SelfID && r.Target != s.SelfID {
			return
		}
		if r.Result == 4 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1100, map[string]string{"s": skillName(r.ID, r.Level)})
			}
			return
		}
		if r.Result > 3 {
			switch r.Result {
			case 5:
				a.systemMessage(1, 233, nil)
			case 11:
				a.systemMessage(1, 317, nil)
			}
			return
		}
		level := r.Level
		if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
		def, _ := a.skillDefinition(r.ID, level)
		name := def.Name
		target := a.chatEntityName(r.Target)
		if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
		if r.Result == 3 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1108, map[string]string{"s": name, "t": target})
			} else {
				a.systemMessage(1, 1306, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
			}
			return
		}
		id := 1101
		if r.Result == 1 {
			id = 1102
		}
		if def.Effect == 2 {
			id = 1104
			if r.Target == s.SelfID {
				id = 1103
			}
		}
		style := uint8(0)
		if r.Source != s.SelfID {
			style = 1
			id = 1301
			if r.Result == 1 {
				id = 1302
			}
			if def.Effect == 2 {
				id = 1303
				style = 4
			}
		}
		if r.HP == 0 && r.MP == 0 && r.SP == 0 {
			notice := 1106
			if r.Source != s.SelfID {
				notice = 1305
			}
			a.systemMessage(style, notice, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source)})
			return
		}
		for poolIndex, amount := range []uint16{r.HP, r.MP, r.SP} {
			if amount > 0 {
				a.combatMessage(style, id, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(amount)), "hp": a.combatPoolLabel(poolIndex, def.Effect != 2)})
			}
		}
```

</details>

## Opcode 051a

**`0x051A` — SkillExtraDamage**

Reports extra damage from a skill.

Declarations: [packet.SkillExtraDamage](../../server/internal/packet/packet.go#L200), [proto.SkillExtraDamage](../../internal/proto/opcodes.go#L186).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [skillHit (server/internal/world/skillattack.go)](../../server/internal/world/skillattack.go#L176)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L954), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L58), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L313)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>skillHit — server/internal/world/skillattack.go</summary>

[Source definition](../../server/internal/world/skillattack.go#L176)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U32(x.Mob.ID)` → `w.U16(k.SkillID)` → `w.U8(k.Level)` → `w.U16(x.DamageHP)` → `w.U16(0)` → `w.U16(0)`.

```go
func (s *Session) skillHit(target uint32, def *db.SkillDef, k db.CharacterSkill, first bool) bool {
	ch := s.char
	mob, ok := MobByID(ch.MapID, target)
	if !ok || mob.CurrentHP == 0 {
		return false
	}
	md := db.MustDefs().Mobs[mob.MobID]
	if md == nil || mobFriendly(md, s.faction) {
		return false
	}
	s.breakStealth()
	stats := s.stats()
	mc, _ := MobCombatByID(ch.MapID, target)
	drain := first && def.TypeDetail == detailDrain
	op := opSkillOther
	switch {
	case drain:
		op = opSkillDrain
	case first:
		op = packet.SkillUse
	}
	lapisDebuff := s.itemAttacking && def.TypeEffect == typeEffectDebuff
	SetMobAggro(ch.MapID, target, ch.ID)
	s.lastCombatAt = time.Now()
	if !playerSkillHits(&stats, &mc, md, def) {
		recordMobAIMiss(ch.MapID, mob.ID, ch.ID)
		if lapisDebuff {
			return true
		}
		s.log.Printf("GX Server World skill miss skill_id=%d level=%d mob_global_id=%d mob_id=%d", k.SkillID, k.Level, mob.ID, mob.MobID)
		frame := buildSkillUseResult(op, attackResultMiss, ch.ID, mob.ID, k.SkillID, k.Level, 0, 0, 0)
		if drain {
			frame = buildSkillDrainResult(attackResultMiss, ch.ID, mob.ID, k.SkillID, k.Level, [3]uint16{}, [3]uint16{})
		}
		sendNear(ch.MapID, mob.PosX, mob.PosZ, CombatRadius, frame, "skill use (miss)")
		return true
	}
	current := damagePools{mob.CurrentHP}
	maximum := damagePools{mob.MaxHP}
	damage, crit := playerSkillDamage(&stats, &mc, def, current, maximum)
	r, ok := DamageMobFrom(ch.MapID, target, uint32(max(damage[0], 0)), ch.ID)
	if !ok {
		return false
	}
	AddMobAggro(ch.MapID, target, ch.ID, hitAggro(&stats, def.Aggro))
	code := uint8(attackSuccessNormal)
	if crit {
		code = attackResultCritical
	}
	dealt := [3]uint16{r.DamageHP}
	frame := buildSkillUseResult(op, code, ch.ID, r.Mob.ID, k.SkillID, k.Level, dealt[0], 0, 0)
	if drain {
		// A monster has only an HP pool. Fixed SP/MP drains still restore the
		// spell's amount to the caster on each hit without debiting the monster.
		var mpDrain, spDrain uint32
		if def.DamageType < 3 {
			mpDrain, spDrain = uint32(max(damage[2], 0)), uint32(max(damage[1], 0))
		}
		hp, mp, sp := s.healDelta(uint32(dealt[0]), mpDrain, spDrain)
		frame = buildSkillDrainResult(code, ch.ID, r.Mob.ID, k.SkillID, k.Level, dealt,
			[3]uint16{uint16(min(hp, 65535)), uint16(min(sp, 65535)), uint16(min(mp, 65535))})
		s.persist()
	}
	if !lapisDebuff {
		sendNear(ch.MapID, r.Mob.PosX, r.Mob.PosZ, CombatRadius, frame, "skill use")
	}
	if drain {
		st := s.stats()
		s.send(buildCurrentHitpoints(&st), "0x0521 current hp after drain")
	}
	alive := s.resolveMobDamage(&r)
	if alive && !drain && def.AddDamageHP != 0 {
		add := extraSkillDamage(def, 100-mobLevelPenalty(stats.Level, mc.Level))
		if x, ok := DamageMobFrom(ch.MapID, target, add[0], ch.ID); ok {
			w := packet.New(packet.SkillExtraDamage)
			w.U32(ch.ID)
			w.U32(x.Mob.ID)
			w.U16(k.SkillID)
			w.U8(k.Level)
			w.U16(x.DamageHP)
			w.U16(0)
			w.U16(0)
			sendNear(ch.MapID, x.Mob.PosX, x.Mob.PosZ, CombatRadius, w.MustFinish(), "0x051A skill extra damage")
			alive = s.resolveMobDamage(&x)
		}
	}
	// TypeEffect 3 leaves the skill on the mob (CMob::AddApplySkill).
	if alive && def.TypeEffect == typeEffectDebuff {
		if speed, ok := ApplyMobEffect(ch.MapID, target, ch.ID, def); ok {
			if lapisDebuff {
				sendNear(ch.MapID, r.Mob.PosX, r.Mob.PosZ, CombatRadius, frame, "skill use")
			}
			if speed != nil {
				sendNear(ch.MapID, r.Mob.PosX, r.Mob.PosZ, BroadcastRadius, speed, "0x0609 mob speed")
			}
		}
	}
	if alive {
		s.gemCastsOnMob(target, weaponGemSkills(s.items)) // AttackItemOption(CMob); a gem cast skips it
	}
	return alive
}
```

</details>

<details><summary>DecodeSkillExtra — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L145)

**Field operations in source order** — `r.U32()` → `r.U32()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillExtra(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Source, m.Target, m.ID, m.Level = r.U32(), r.U32(), r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if err = r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill extra: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:954</summary>

[Source branch](../../internal/game/state.go#L954)

```go
case proto.SkillUserExtraDamage, proto.SkillExtraDamage:
		result, err := proto.DecodeSkillExtra(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkillExtra = result
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:58</summary>

[Source branch](../../internal/app/skill_feedback.go#L58)

```go
case proto.SkillUserExtraDamage, proto.SkillExtraDamage:
		r := a.state.LastSkillExtra
		source, target, value = r.Source, r.Target, r.HP
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:313</summary>

[Source branch](../../internal/app/system_chat.go#L313)

```go
case proto.SkillUserExtraDamage, proto.SkillExtraDamage:
		a.extraDamageSystemChat()
```

</details>

## Opcode 051b

**`0x051B` — SkillMobReflectedDamage**

Reports reflected skill damage involving a mob target.

Declarations: [proto.SkillMobReflectedDamage](../../internal/proto/opcodes.go#L187).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [reflectToMob (server/internal/world/playereffects.go)](../../server/internal/world/playereffects.go#L490)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L960), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L61)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>reflectToMob — server/internal/world/playereffects.go</summary>

[Source definition](../../server/internal/world/playereffects.go#L490)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U32(mobGlobalID)` → `w.U16(r.DamageHP)` → `w.U16(0)` → `w.U16(0)`.

```go
func (s *Session) reflectToMob(mobGlobalID uint32, damage [3]uint16) {
	if damage[0] == 0 {
		return
	}
	ch := s.char
	r, ok := DamageMobFrom(ch.MapID, mobGlobalID, uint32(damage[0]), ch.ID)
	if !ok {
		return
	}
	w := packet.New(0x051B)
	w.U32(ch.ID)
	w.U32(mobGlobalID)
	w.U16(r.DamageHP)
	w.U16(0)
	w.U16(0)
	sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius, w.MustFinish(), "0x051B reflected hit")
	s.resolveMobDamage(&r)
}
```

</details>

<details><summary>DecodeReflectedDamage — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L164)

**Field operations in source order** — `r.U32()` → `r.U32()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeReflectedDamage(p []byte) (m ReflectedDamage, err error) {
	r := NewReader(p)
	m.Source, m.Target = r.U32(), r.U32()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if err = r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("reflected damage: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type ReflectedDamage struct {
	Source, Target uint32
	HP, SP, MP     uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:960</summary>

[Source branch](../../internal/game/state.go#L960)

```go
case proto.SkillUserReflectedDamage, proto.SkillMobReflectedDamage:
		result, err := proto.DecodeReflectedDamage(p)
		if err != nil {
			return fail(err)
		}
		s.LastReflectedDamage = result
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:61</summary>

[Source branch](../../internal/app/skill_feedback.go#L61)

```go
case proto.SkillUserReflectedDamage, proto.SkillMobReflectedDamage:
		r := a.state.LastReflectedDamage
		source, target, value = r.Source, r.Target, r.HP
		label = lblReflected
```

</details>

## Opcode 051c

**`0x051C` — CharacterDeathState**

Synchronizes character death state separately from the death event.

Declarations: [packet.CharacterDeathState](../../server/internal/packet/packet.go#L202), [proto.CharacterDeathState](../../internal/proto/opcodes.go#L189).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterDeathState (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1495), [buildCharacterSpeed (server/internal/world/playereffects.go)](../../server/internal/world/playereffects.go#L175)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L730)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterDeathState — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1495)

**Field operations in source order** — `w.U32(characterID)` → `w.U8(0x07)` → `w.U8(0x02)`.

```go
func buildCharacterDeathState(characterID uint32) []byte {
	w := packet.New(packet.CharacterDeathState)
	w.U32(characterID)
	w.U8(0x07)
	w.U8(0x02)
	return w.MustFinish()
}
```

</details>

<details><summary>buildCharacterSpeed — server/internal/world/playereffects.go</summary>

[Source definition](../../server/internal/world/playereffects.go#L175)

**Field operations in source order** — `w.U32(id)` → `w.U8(sp.attack)` → `w.U8(sp.move)`.

```go
func buildCharacterSpeed(id uint32, sp playerSpeeds) []byte {
	w := packet.New(packet.CharacterDeathState)
	w.U32(id)
	w.U8(sp.attack)
	w.U8(sp.move)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeCharacterSpeed — internal/proto/speed.go</summary>

[Source definition](../../internal/proto/speed.go#L10)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()`.

```go
func DecodeCharacterSpeed(p []byte) (m CharacterSpeed, err error) {
	r := NewReader(p)
	m.ID, m.Attack, m.Move = r.U32(), r.U8(), r.U8()
	return m, r.Err()
}
```

```go
type CharacterSpeed struct {
	ID           uint32
	Attack, Move uint8
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:730</summary>

[Source branch](../../internal/game/state.go#L730)

```go
case proto.CharacterDeathState:
		m, err := proto.DecodeCharacterSpeed(p)
		if err != nil {
			return fail(err)
		}
		e := &s.Self
		if m.ID != s.SelfID {
			e = s.Entities[m.ID]
			if e == nil {
				e = &Entity{Kind: KindUser, ID: m.ID}
				s.Entities[m.ID] = e
			}
		}
		e.Speed = &m
```

</details>

## Opcode 051d

**`0x051D` — CharacterMountShape**

Synchronizes visible mount appearance.

Declarations: [packet.CharacterMountShape](../../server/internal/packet/packet.go#L201), [proto.CharacterMountShape](../../internal/proto/opcodes.go#L188).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [enterFrames (server/internal/world/view.go)](../../server/internal/world/view.go#L360)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L487)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>enterFrames — server/internal/world/view.go</summary>

[Source definition](../../server/internal/world/view.go#L360)

**Field operations in source order** — `w.U32(p.CharacterID)` → `w.U8(shape)`.

```go
func (p *ConnectedPlayer) enterFrames() [][]byte {
	frames := [][]byte{p.EnteredMapPacket(), p.ShapePacket(), p.MovePacket(), p.visibilityPacket(), buildVehicleState(p.vehicleState())}
	if look := p.formLook.Load(); look != nil {
		frames = append(frames, buildFormAppearance(p.CharacterID, *look))
	}
	p.mu.Lock()
	sp, known := p.speeds, p.speedKnown
	ladderIndex, ladderMode := p.ladderIndex, p.ladderMode
	p.mu.Unlock()
	if ladderMode != 0 {
		frames = append(frames, buildLadderState(p.CharacterID, ladderIndex, ladderMode))
	}
	if known {
		frames = append(frames, buildCharacterSpeed(p.CharacterID, sp))
	}
	if shape := p.mountShape(); shape != 0 {
		w := packet.New(packet.CharacterMountShape)
		w.U32(p.CharacterID)
		w.U8(shape)
		frames = append(frames, w.MustFinish())
	}
	if p.IsSitting() {
		frames = append(frames, p.SitMotionPacket())
	}
	if title := p.currentShopTitle(); title != "" {
		frames = append(frames, shopBubbleFrame(p.CharacterID, title))
	}
	return frames
}
```

</details>

<details><summary>DecodeMountShape — internal/proto/vehicle.go</summary>

[Source definition](../../internal/proto/vehicle.go#L24)

**Field operations in source order** — `r.U32()` → `r.U8()`.

```go
func DecodeMountShape(p []byte) (MountShape, error) {
	r := NewReader(p)
	v := MountShape{ID: r.U32(), Shape: r.U8()}
	return v, r.Err()
}
```

```go
type MountShape struct {
	ID    uint32
	Shape uint8
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:487</summary>

[Source branch](../../internal/game/state.go#L487)

```go
case proto.CharacterMountShape:
		shape, err := proto.DecodeMountShape(p)
		if err != nil {
			return fail(err)
		}
		if shape.ID == s.SelfID {
			if s.Self.VehicleKnown {
				break
			}
			s.Self.MountShape = shape.Shape
			if s.vehicleShapeExpected {
				s.vehicleShapeExpected = false
			} else {
				s.Self.Mounted = shape.Shape != 0
			}
		} else {
			e := s.Entities[shape.ID]
			if e == nil {
				e = &Entity{Kind: KindUser, ID: shape.ID}
				s.Entities[shape.ID] = e
			}
			if !e.VehicleKnown {
				e.MountShape, e.Mounted = shape.Shape, shape.Shape != 0
			}
		}
```

</details>

## Opcode 051e

**`0x051E` — LevelUpOther**

Announces a level increase for another character.

Declarations: [packet.LevelUpOther](../../server/internal/packet/packet.go#L80), [proto.LevelUpOther](../../internal/proto/opcodes.go#L64).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildLevelUp (server/internal/world/combat.go)](../../server/internal/world/combat.go#L642)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L980), [confirmedPlayerFeedback (internal/app/player_feedback.go)](../../internal/app/player_feedback.go#L41), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L173)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildLevelUp — server/internal/world/combat.go</summary>

[Source definition](../../server/internal/world/combat.go#L642)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U16(ch.Level)` → `w.U16(ch.StatPoint)` → `w.U16(ch.SkillPoint)` → `w.U32(prev)` → `w.U32(next)`.

```go
func buildLevelUp(op packet.Opcode, ch *db.Character) []byte {
	prev, next := expBounds(ch)
	w := packet.New(op)
	w.U32(ch.ID)
	w.U16(ch.Level)
	w.U16(ch.StatPoint)
	w.U16(ch.SkillPoint)
	w.U32(prev)
	w.U32(next)
	return w.MustFinish()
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

<details><summary>Apply — internal/game/state.go:980</summary>

[Source branch](../../internal/game/state.go#L980)

```go
case proto.LevelUpSelf, proto.LevelUpOther:
		r := proto.NewReader(p)
		id, level, stats, skills := r.U32(), r.U16(), r.U16(), r.U16()
		prev, next := r.U32(), r.U32()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		for i, c := range s.Slots {
			if c.ID == id {
				// Native/Rapture levelUp grants +1 to the job's primary
				// attribute per level; it is not an allocated stat point.
				if level > c.Level && c.Class < 6 {
					var d proto.StatPoints
					d[[...]int{0, 2, 1, 5, 3, 4}[c.Class]] = level - c.Level
					addAttributes(&c, d)
				}
				c.Level = level
				s.Slots[i] = c
			}
		}
		if id == s.SelfID {
			s.Details.StatPoint, s.Details.SkillPoint = stats, skills
			s.Details.PrevExp, s.Details.NextExp = prev, next
		}
```

</details>

<details><summary>confirmedPlayerFeedback — internal/app/player_feedback.go:41</summary>

[Source branch](../../internal/app/player_feedback.go#L41)

```go
case proto.LevelUpSelf, proto.LevelUpOther:
		r := proto.NewReader(p)
		id, level := r.U32(), r.U16()
		// GM point updates reuse 0508 without increasing the level.
		if id != a.state.SelfID || level > previousLevel {
			a.queuePlayerFeedback(id, proto.PlayerLevelFeedback)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:173</summary>

[Source branch](../../internal/app/system_chat.go#L173)

```go
case proto.LevelUpSelf, proto.LevelUpOther:
		r := proto.NewReader(p)
		id, level := r.U32(), r.U16()
		message := 218
		if id == s.SelfID {
			message = 217
		}
		a.systemMessage(3, message, map[string]string{"p": a.chatEntityName(id), "v": number(uint32(level))})
```

</details>

## Opcode 051f

**`0x051F` — CharacterMaxHpMpSp**

Updates the character's maximum HP, MP and SP.

Declarations: [packet.CharacterMaxHpMpSp](../../server/internal/packet/packet.go#L129), [proto.CharacterMaxHpMpSp](../../internal/proto/opcodes.go#L112).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMaxHPMPSP (server/internal/world/character.go)](../../server/internal/world/character.go#L464)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1004)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMaxHPMPSP — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L464)

**Field operations in source order** — `w.U32(charID(ch))` → `w.U32(s.MaxHP)` → `w.U32(s.MaxMP)` → `w.U32(s.MaxSP)`.

```go
func buildMaxHPMPSP(ch *db.Character, s *CharacterStats) []byte {
	w := packet.New(packet.CharacterMaxHpMpSp)
	w.U32(charID(ch))
	w.U32(s.MaxHP)
	w.U32(s.MaxMP)
	w.U32(s.MaxSP)
	return w.MustFinish()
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

<details><summary>Apply — internal/game/state.go:1004</summary>

[Source branch](../../internal/game/state.go#L1004)

```go
case proto.CharacterMaxHpMpSp:
		r := proto.NewReader(p)
		id, hp, mp, sp := r.U32(), r.U32(), r.U32(), r.U32()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		if id == s.SelfID {
			s.Details.MaxHP, s.Details.MaxMP, s.Details.MaxSP = hp, mp, sp
		}
```

</details>

## Opcode 0520

**`0x0520` — PartyBadge**

Updates a character's visible party or raid badge.

Declarations: [packet.PartyBadge](../../server/internal/packet/packet.go#L51), [proto.PartyBadge](../../internal/proto/opcodes.go#L35).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyBadge (server/internal/world/party.go)](../../server/internal/world/party.go#L216)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L161), [Apply (internal/game/state.go)](../../internal/game/state.go#L654)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyBadge — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L216)

**Field operations in source order** — `w.U32(p.CharacterID)` → `w.U8(kind)`.

```go
func partyBadge(p *ConnectedPlayer) {
	kind := uint8(0)
	if pt := partyOf(p); pt != nil {
		kind = 1
		if pt.leaderPlayer() == p {
			kind = 2
		}
	}
	w := packet.New(packet.PartyBadge)
	w.U32(p.CharacterID)
	w.U8(kind)
	frame := w.MustFinish()
	x, z := p.PositionXZ()
	sendNear(p.MapID(), x, z, BroadcastRadius, frame, "0x0520 party badge")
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

<details><summary>applyParty — internal/game/party.go:161</summary>

[Source branch](../../internal/game/party.go#L161)

```go
case proto.PartyBadge:
		r := proto.NewReader(p)
		id, kind := r.U32(), r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		if e := s.Entities[id]; e != nil {
			e.PartyBadge = kind
		}
		if id == s.SelfID {
			s.Self.PartyBadge = kind
		}
```

</details>

<details><summary>Apply — internal/game/state.go:654</summary>

[Source branch](../../internal/game/state.go#L654)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0521

**`0x0521` — CharacterCurrentHitpoints**

Synchronizes current character HP and the resource values present in the variant.

Declarations: [packet.CharacterCurrentHitpoints](../../server/internal/packet/packet.go#L130), [proto.CharacterCurrentHitpoints](../../internal/proto/opcodes.go#L113).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCurrentHitpoints (server/internal/world/character.go)](../../server/internal/world/character.go#L456)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1071)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCurrentHitpoints — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L456)

**Field operations in source order** — `w.U32(s.CurrentHP)` → `w.U32(s.CurrentMP)` → `w.U32(s.CurrentSP)`.

```go
func buildCurrentHitpoints(s *CharacterStats) []byte {
	w := packet.New(packet.CharacterCurrentHitpoints)
	w.U32(s.CurrentHP)
	w.U32(s.CurrentMP)
	w.U32(s.CurrentSP)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodePools — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L9)

**Field operations in source order** — `r.U32()` → `r.U32()` → `r.U32()`.

```go
func DecodePools(p []byte) (m Pools, err error) {
	r := NewReader(p)
	m.HP, m.MP, m.SP = r.U32(), r.U32(), r.U32()
	return m, r.Err()
}
```

```go
type Pools struct{ HP, MP, SP uint32 }
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1071</summary>

[Source branch](../../internal/game/state.go#L1071)

```go
case proto.CharacterCurrentHitpoints:
		pools, err := proto.DecodePools(p)
		if err != nil {
			return fail(err)
		}
		s.Pools = pools
```

</details>

## Opcode 0522

**`0x0522` — CharacterPvPKills**

Updates the client's character PvP kill display.

Declarations: [proto.CharacterPvPKills](../../internal/proto/opcodes.go#L114).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [gmSet (server/internal/world/gm.go)](../../server/internal/world/gm.go#L542), [killPCToCount (server/internal/world/pvpdeath.go)](../../server/internal/world/pvpdeath.go#L150)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L421)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>gmSet — server/internal/world/gm.go</summary>

[Source definition](../../server/internal/world/gm.go#L542)

**Field operations in source order** — `w.U32(next.ID)` → `w.U32(next.Kills)`.

```go
func (s *Session) gmSet(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("%s", gmSetUsage)
	}
	field := strings.ToLower(args[0])
	if field == "level" {
		return s.gmSetLevel(args[1:])
	}
	var cap uint64
	switch field {
	case "money":
		cap = db.MoneyCap
	case "kill":
		cap = pvpKillCap
	case "str", "dex", "rec", "int", "wis", "luc", "statpoint", "skillpoint":
		cap = db.BaseStatCap
	default:
		return fmt.Errorf("%s", gmSetUsage)
	}
	// Saturate while parsing so even an arbitrarily large decimal cannot overflow.
	var value uint64
	if args[1] == "" {
		return fmt.Errorf("amount must be a non-negative integer")
	}
	for _, digit := range args[1] {
		if digit < '0' || digit > '9' {
			return fmt.Errorf("amount must be a non-negative integer")
		}
		value = min(value*10+uint64(digit-'0'), cap)
	}
	next := *s.char
	switch field {
	case "money":
		next.Money = uint32(value)
	case "kill":
		next.Kills = uint32(value)
	case "str":
		next.Str = uint16(value)
	case "dex":
		next.Dex = uint16(value)
	case "rec":
		next.Rec = uint16(value)
	case "int":
		next.Int = uint16(value)
	case "wis":
		next.Wis = uint16(value)
	case "luc":
		next.Luc = uint16(value)
	case "statpoint":
		next.StatPoint = uint16(value)
	case "skillpoint":
		next.SkillPoint = uint16(value)
	}
	points := field == "statpoint" || field == "skillpoint"
	stat := field != "money" && field != "kill" && !points
	if stat {
		normalize(&next)
	}
	if err := db.SaveCharacter(&next); err != nil {
		return err
	}
	*s.char = next
	s.syncPlayer()
	if field == "money" {
		s.send(buildSetMoney(next.Money), "GM set money")
	} else if points {
		// Unspent points are shown by the level-up record, which carries both.
		s.send(buildLevelUp(packet.LevelUpSelf, &next), "GM set points")
	} else if field == "kill" {
		s.send(buildKillCountUpdate(0, next.Kills), "GM set kills")
		w := packet.New(0x0522)
		w.U32(next.ID)
		w.U32(next.Kills)
		frame := w.MustFinish()
		s.send(frame, "GM set rank")
		s.sendToViewers(frame, "GM set rank (view)")
	} else {
		s.send(buildStatsReset(next.StatPoint, next.Str, next.Rec, next.Int, next.Wis, next.Dex, next.Luc), "GM set base stats")
		// 0214 resets the client's displayed claim stage; restore the actual
		// unchanged stages immediately without reopening any reward.
		s.send(buildPvPRewardStatus(&next), "GM set unchanged PvP rewards")
		s.sendStatPackets()
		s.partyPools()
	}
	s.gmReply(fmt.Sprintf("GM: %s set to %d.", field, value))
	return nil
}
```

</details>

<details><summary>killPCToCount — server/internal/world/pvpdeath.go</summary>

[Source definition](../../server/internal/world/pvpdeath.go#L150)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U32(ch.Kills)`.

```go
func (s *Session) killPCToCount(count uint32) {
	if count == 0 {
		return
	}
	ch := s.char
	for range min(count, uint32(255*len(s.quests))) {
		s.questKillPC()
	}
	if ch.Kills >= pvpKillCap {
		return
	}
	added := min(count, pvpKillCap-ch.Kills)
	ch.Kills += added
	s.persist()
	addKillCountBatch(s.faction, added, s.log) // CWorld::AddKillCount for the killer's country
	s.send(buildKillCountUpdate(0, ch.Kills), "0x020E kills")
	w := packet.New(0x0522)
	w.U32(ch.ID)
	w.U32(ch.Kills)
	frame := w.MustFinish()
	s.send(frame, "0x0522 kill count")
	s.sendToViewers(frame, "0x0522 kill count (view)")
}
```

</details>

<details><summary>DecodeVisiblePvPKills — internal/proto/pvp_count.go</summary>

[Source definition](../../internal/proto/pvp_count.go#L27)

**Field operations in source order** — `r.U32()` → `r.U32()`.

```go
func DecodeVisiblePvPKills(p []byte) (VisiblePvPKills, error) {
	r := NewReader(p)
	v := VisiblePvPKills{ID: r.U32(), Kills: r.U32()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if r.Remaining() != 0 {
		return v, fmt.Errorf("visible pvp kills: %d trailing bytes", r.Remaining())
	}
	return v, nil
}
```

```go
type VisiblePvPKills struct{ ID, Kills uint32 }
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:421</summary>

[Source branch](../../internal/game/state.go#L421)

```go
case proto.CharacterPvPKills:
		value, err := proto.DecodeVisiblePvPKills(p)
		if err != nil {
			return fail(err)
		}
		entity := &s.Self
		if value.ID != s.SelfID {
			entity = s.Entities[value.ID]
			if entity == nil {
				entity = &Entity{Kind: KindUser, ID: value.ID}
				s.Entities[value.ID] = entity
			}
		}
		entity.PvPKills, entity.PvPKillsKnown = value.Kills, true
		if entity.Shape != nil {
			entity.Shape.Kills = value.Kills
		}
		if value.ID == s.SelfID {
			s.Details.Kills = value.Kills
		}
```

</details>

## Opcode 0523

**`0x0523` — ShopBubble**

Toggles the visible personal-shop bubble on a character.

Declarations: [proto.ShopBubble](../../internal/proto/myshop.go#L26).

Source notes: Personal markets (setup market): the request and reply opcodes of CUser::PacketMyShop (0x2301-0x230e) and the bubble broadcast 0x0523.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [shopBubbleFrame (server/internal/world/myshop.go)](../../server/internal/world/myshop.go#L104)

**Client receive paths:** [applyMyShop (internal/game/myshop.go)](../../internal/game/myshop.go#L141), [Apply (internal/game/state.go)](../../internal/game/state.go#L640)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>shopBubbleFrame — server/internal/world/myshop.go</summary>

[Source definition](../../server/internal/world/myshop.go#L104)

**Field operations in source order** — `w.U32(id)` → `w.U8(0)` → `w.U8(1)` → `w.U8(uint8(len(title)))` → `w.Bytes([]byte(title))`.

```go
func shopBubbleFrame(id uint32, title string) []byte {
	w := packet.New(opShopBubble)
	w.U32(id)
	if title == "" {
		w.U8(0)
		return w.MustFinish()
	}
	w.U8(1)
	w.U8(uint8(len(title)))
	w.Bytes([]byte(title))
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeShopBubble — internal/proto/myshop.go</summary>

[Source definition](../../internal/proto/myshop.go#L144)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.Bytes(n)`.

```go
func DecodeShopBubble(p []byte) (id uint32, title string, err error) {
	r := NewReader(p)
	id = r.U32()
	on := r.U8()
	if on != 0 {
		n := int(r.U8())
		if on != 1 || n > MyShopTitleBytes || n != r.Remaining() {
			return id, "", fmt.Errorf("invalid market message length %d", n)
		}
		title = textwire.Decode(r.Bytes(n))
	} else if r.Remaining() != 0 {
		return id, "", fmt.Errorf("trailing bytes in closed market sign")
	}
	return id, title, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>applyMyShop — internal/game/myshop.go:141</summary>

[Source branch](../../internal/game/myshop.go#L141)

```go
case proto.ShopBubble:
		id, title, err := proto.DecodeShopBubble(p)
		if err != nil {
			return err
		}
		checked := chatguard.Filter(title, false)
		title = checked.Text
		if checked.Impersonation {
			title = "[Message hidden]"
		}
		if title == "" {
			delete(s.ShopSigns, id)
		} else if id != 0 && (id == s.SelfID || s.Entities[id] != nil) {
			if s.ShopSigns == nil {
				s.ShopSigns = make(map[uint32]string)
			}
			s.ShopSigns[id] = title
		}
		if e := s.Entities[id]; e != nil {
			e.ShopTitle = title
		}
		if id == s.SelfID {
			s.Self.ShopTitle = title
		}
```

</details>

<details><summary>Apply — internal/game/state.go:640</summary>

[Source branch](../../internal/game/state.go#L640)

```go
case proto.MyShopBegin, proto.MyShopCancel, proto.MyShopOpen, proto.MyShopStop, proto.MyShopAdd, proto.MyShopRemove, proto.MyShopPrice, proto.MyShopSold, proto.MyShopEnter, proto.MyShopList, proto.MyShopStock, proto.MyShopBuy, proto.MyShopClosed, proto.MyShopLeave, proto.ShopBubble:
		if err := s.applyMyShop(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0526

**`0x0526` — CharacterAdditionalStats**

Sends the character's additional derived stats.

Declarations: [packet.CharacterAdditionalStats](../../server/internal/packet/packet.go#L131), [proto.CharacterAdditionalStats](../../internal/proto/opcodes.go#L115).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildAdditionalStats (server/internal/world/character.go)](../../server/internal/world/character.go#L438)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L709)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildAdditionalStats — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L438)

**Field operations in source order** — `w.U32(v)`.

```go
func buildAdditionalStats(s *CharacterStats) []byte {
	w := packet.New(packet.CharacterAdditionalStats)
	for _, v := range []uint32{s.Str, s.Rec, s.Int, s.Wis, s.Dex, s.Luc, s.MinAttack, s.MaxAttack,
		s.MinMagic, s.MaxMagic, s.Defense, s.Resistance} {
		w.U32(v)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeAdditionalStats — internal/proto/stats.go</summary>

[Source definition](../../internal/proto/stats.go#L39)

**Field operations in source order** — `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()`.

```go
func DecodeAdditionalStats(p []byte) (s AdditionalStats, err error) {
	r := NewReader(p)
	s.Str, s.Rec, s.Int, s.Wis, s.Dex, s.Luc = r.U32(), r.U32(), r.U32(), r.U32(), r.U32(), r.U32()
	s.MinAttack, s.MaxAttack, s.MinMagic, s.MaxMagic, s.Defense, s.Resistance = r.U32(), r.U32(), r.U32(), r.U32(), r.U32(), r.U32()
	return s, r.Err()
}
```

```go
type AdditionalStats struct {
	Str, Rec, Int, Wis, Dex, Luc             uint32
	MinAttack, MaxAttack, MinMagic, MaxMagic uint32
	Defense, Resistance                      uint32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:709</summary>

[Source branch](../../internal/game/state.go#L709)

```go
case proto.CharacterAdditionalStats:
		stats, err := proto.DecodeAdditionalStats(p)
		if err != nil {
			return fail(err)
		}
		s.Stats, s.StatsKnown = stats, true
```

</details>

## Opcode 0551

**`0x0551` — CharacterResurrect**

Announces character resurrection.

Declarations: [packet.CharacterResurrect](../../server/internal/packet/packet.go#L198), [proto.CharacterResurrect](../../internal/proto/opcodes.go#L184).

Source notes: charId:u32, 5-byte blob 04 46 AF 37 01 (verbatim), x,y,z:f32.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterResurrect (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1511)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1039), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L216), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L292)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterResurrect — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1511)

**Field operations in source order** — `w.U32(characterID)` → `w.U8(kind)` → `w.U32(exp)` → `w.F32(x)` → `w.F32(y)` → `w.F32(z)`.

```go
func buildCharacterResurrect(characterID uint32, kind uint8, exp uint32, x, y, z float32) []byte {
	w := packet.New(packet.CharacterResurrect)
	w.U32(characterID)
	w.U8(kind)
	w.U32(exp)
	w.F32(x)
	w.F32(y)
	w.F32(z)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeResurrection — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L51)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U32()` → `r.F32()` → `r.F32()` → `r.F32()`.

```go
func DecodeResurrection(p []byte) (m Resurrection, err error) {
	r := NewReader(p)
	m.ID, m.Kind, m.Exp = r.U32(), r.U8(), r.U32()
	m.X, m.Y, m.Z = r.F32(), r.F32(), r.F32()
	return m, r.Err()
}
```

```go
type Resurrection struct {
	ID      uint32
	Kind    uint8
	Exp     uint32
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

<details><summary>Apply — internal/game/state.go:1039</summary>

[Source branch](../../internal/game/state.go#L1039)

```go
case proto.CharacterResurrect:
		m, err := proto.DecodeResurrection(p)
		if err != nil {
			return fail(err)
		}
		e := s.Entities[m.ID]
		if m.ID == s.SelfID {
			e = &s.Self
			s.Details.Exp = m.Exp
			s.Target = 0
			s.Duel.Outcome = 0
			s.DeathLossFree = false
			s.GuildDuel.deathLeavePending = false
		}
		if e != nil {
			e.Dead = false
			e.Sitting = false
			e.PositionResetSerial++
			e.ClimbMode = 0
			e.X, e.Y, e.Z = m.X, m.Y, m.Z
			e.Motion = 0
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:216</summary>

[Source branch](../../internal/app/combat_animation.go#L216)

```go
case proto.CharacterResurrect:
		id := proto.NewReader(p).U32()
		if c := a.playerActor(id); c != nil {
			c.ReleaseAction()
		}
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

## Opcode 0553

**`0x0553` — ResurrectRequest**

Requests the applicable resurrection action from the world.

Declarations: [packet.ResurrectRequest](../../server/internal/packet/packet.go#L152), [proto.ResurrectRequest](../../internal/proto/opcodes.go#L141).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L237)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>ReviveChoicePacket — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L73)

**Field operations in source order** — `w.U8(uint8(mode))`.

```go
func ReviveChoicePacket(mode ReviveMode) []byte {
	w := NewWriter(ResurrectRequest)
	w.U8(uint8(mode))
	return w.Bytes()
}
```

```go
type ReviveMode uint8
```

</details>

<details><summary>handleResurrect — server/internal/world/rebirth.go</summary>

[Source definition](../../server/internal/world/rebirth.go#L42)

```go
func (s *Session) handleResurrect(p []byte) {
	if len(p) < 3 || s.char == nil || !s.dead {
		return
	}
	switch p[2] {
	case reviveAtBind, reviveRuneAtBind, reviveRuneHere:
		s.rebirthAtBind()
	case reviveWithParty:
		if !s.inParty() {
			s.rebirthAtBind()
			return
		}
		s.rebirthAt, s.rebirthParty = time.Now().Add(partyRebirthWait), true
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:237</summary>

[Source branch](../../server/internal/world/dispatch.go#L237)

```go
case packet.ResurrectRequest:
		s.handleResurrect(p)
```

</details>

## Opcode 0554

**`0x0554` — ItemRepair**

Carries the legacy repair request and response. GX ignores repair requests because it has no item durability. The client retains the repair response decoder.

Declarations: [packet.ItemRepair](../../server/internal/packet/packet.go#L153), [proto.ItemRepair](../../internal/proto/opcodes.go#L142).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L239)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L557), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L138)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>DecodeItemRepair — internal/proto/repair.go</summary>

[Source definition](../../internal/proto/repair.go#L10)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U32()`.

```go
func DecodeItemRepair(p []byte) (ItemRepairResult, error) {
	r := NewReader(p)
	v := ItemRepairResult{Bag: r.U8(), Slot: r.U8(), Money: r.U32()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if !(v.Bag == 255 && v.Slot == 255) && (v.Bag > 5 || v.Bag == 0 && v.Slot >= 13 || v.Bag != 0 && v.Slot >= 24) {
		return v, fmt.Errorf("invalid repair position")
	}
	return v, nil
}
```

```go
type ItemRepairResult struct {
	Bag, Slot uint8
	Money     uint32
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:239</summary>

[Source branch](../../server/internal/world/dispatch.go#L239)

```go
case packet.ItemRepair:
```

</details>

<details><summary>Apply — internal/game/state.go:557</summary>

[Source branch](../../internal/game/state.go#L557)

```go
case proto.ItemRepair:
		result, err := proto.DecodeItemRepair(p)
		if err != nil {
			return fail(err)
		}
		s.Details.Money = result.Money
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:138</summary>

[Source branch](../../internal/app/audio.go#L138)

```go
case proto.ItemRepair:
		a.playUISound("ui_repair001.ogg")
```

</details>

## Opcode 0556

**`0x0556` — ReturnToTown**

An opcode-only return-to-town request schedules a living character's bind-point transfer after ten seconds. Movement or combat can cancel the pending transfer.

Declarations: [packet.ReturnToTown](../../server/internal/packet/packet.go#L154), [proto.ReturnToTown](../../internal/proto/opcodes.go#L143).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L22), [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L241)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendTown — internal/app/town_command.go</summary>

[Source definition](../../internal/app/town_command.go#L22)

```go
func (a *App) sendTown(command string) bool {
	alias := a.msg.Get(5076)
	if alias == "" {
		alias = "/return"
	}
	if !strings.EqualFold(command, "/town") && !strings.EqualFold(command, alias) {
		return false
	}
	if err := a.world.Send(proto.NewWriter(proto.ReturnToTown).Bytes()); err != nil {
		a.backToLoginID(12020)
		return true
	}
	a.systemMessage(7, 251, nil)
	return true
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

<details><summary>dispatch — server/internal/world/dispatch.go:241</summary>

[Source branch](../../server/internal/world/dispatch.go#L241)

```go
case packet.ReturnToTown:
		s.handleReturnToTown()
```

</details>

## Opcode 0558

**`0x0558` — SkillDetectInfo**

Reports skill detection information to the client.

Declarations: [packet.SkillDetectInfo](../../server/internal/packet/packet.go#L196), [proto.SkillDetectInfo](../../internal/proto/opcodes.go#L183).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildDetectInfo (server/internal/world/skillonce.go)](../../server/internal/world/skillonce.go#L110)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L942), [applyWorldPresentation (internal/app/world_packets.go)](../../internal/app/world_packets.go#L287)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildDetectInfo — server/internal/world/skillonce.go</summary>

[Source definition](../../server/internal/world/skillonce.go#L110)

**Field operations in source order** — `w.U32(attr)` → `w.U16(level)` → `w.U8(0)`.

```go
func buildDetectInfo(attr uint32, level uint16) []byte {
	w := packet.New(packet.SkillDetectInfo)
	w.U32(attr)
	w.U16(level)
	w.U8(0)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeDetectInfo — internal/proto/detect.go</summary>

[Source definition](../../internal/proto/detect.go#L9)

**Field operations in source order** — `r.U32()` → `r.U16()` → `r.U8()`.

```go
func DecodeDetectInfo(p []byte) (v DetectInfo, err error) {
	r := NewReader(p)
	v.DefenseElement, v.Level = r.U32(), r.U16()
	r.U8() // reserved byte
	return v, r.Err()
}
```

```go
type DetectInfo struct {
	DefenseElement uint32
	Level          uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:942</summary>

[Source branch](../../internal/game/state.go#L942)

```go
case proto.SkillDetectInfo:
		result, err := proto.DecodeDetectInfo(p)
		if err != nil {
			return fail(err)
		}
		s.LastDetectInfo = result
```

</details>

<details><summary>applyWorldPresentation — internal/app/world_packets.go:287</summary>

[Source branch](../../internal/app/world_packets.go#L287)

```go
if op == proto.SkillDetectInfo {
		v := a.state.LastDetectInfo
		a.questMessage(fmt.Sprintf("Detection: level %d, defense element %s.", v.Level, elementName(uint8(v.DefenseElement), a.msg)))
	}
```

</details>
