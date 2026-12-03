package scene

import (
	"fmt"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// Bone indices: 0x417220/0x552400/0x410920, verified by the native
// ep5_weapon_bindings.json probes. IT2 archetypes follow Parsec ItmCharacterCode.
var itemBones = map[string][4]int{
	"humf": {24, 14, 10, 0}, "huwf": {27, 17, 13, 1}, "humm": {24, 14, 10, 2}, "huwm": {27, 17, 13, 3},
	"elmr": {22, 14, 10, 4}, "elwr": {26, 18, 14, 5}, "elmm": {26, 17, 13, 6}, "elwm": {26, 18, 14, 7},
	"vimm": {22, 14, 10, 8}, "viwm": {28, 21, 16, 9}, "vimr": {24, 14, 10, 10}, "viwr": {30, 20, 16, 11},
	"demf": {24, 14, 10, 12}, "dewf": {28, 18, 14, 13}, "demr": {24, 14, 10, 14}, "dewr": {28, 18, 14, 15},
}

type attachment struct {
	enchant               *weaponEnchant
	glow                  *Effect
	glowTime              float64
	part                  *Part
	bone                  int
	extra                 render.M4
	cut                   bool
	hideEnchant, hideGlow bool
}

func itemBaseType(typ uint8) uint8 {
	switch typ {
	case 34, 69, 75, 84, 90:
		return 19
	}
	if family := effect.WeaponFamily(typ); family != 0 {
		return family
	}
	return typ
}

func (s *Assets) itemTablePath(typ uint8) string {
	file := fmt.Sprintf("Item/%02d.ITM", typ)
	if _, ok := s.Arc.Lookup(file); !ok {
		file = fmt.Sprintf("Item/%02d.ITM", itemBaseType(typ))
	}
	return file
}

func (s *Assets) itemRecord(typ, index uint8) (string, string, *model.ITM, *model.ItemModel, error) {
	file := s.itemTablePath(typ)
	if s.itemTables == nil {
		s.itemTables = map[string]*model.ITM{}
		s.itemParts = map[string]*Part{}
	}
	table := s.itemTables[file]
	if table == nil {
		b, err := s.Arc.ReadFile(file)
		if err != nil {
			return "", "", nil, nil, err
		}
		table, err = model.ParseITM(b)
		if err != nil {
			return "", "", nil, nil, err
		}
		s.itemTables[file] = table
	}
	if int(index) >= len(table.Records) {
		return "", "", nil, nil, fmt.Errorf("%s model %d out of range", file, index)
	}
	rec := &table.Records[index]
	if rec.Mesh < 0 || int(rec.Mesh) >= len(table.Meshes) || rec.Texture < 0 || int(rec.Texture) >= len(table.Textures) {
		return "", "", nil, nil, fmt.Errorf("%s model %d has no valid mesh/texture", file, index)
	}
	mesh := path.Base(strings.ReplaceAll(table.Meshes[rec.Mesh], `\`, "/"))
	texture := path.Base(strings.ReplaceAll(table.Textures[rec.Texture], `\`, "/"))
	return "Item/3DO/" + mesh, "Item/DDS/" + DDSName(texture), table, rec, nil
}

func (s *Assets) readItemGeometry(file string) ([]render.Vertex, []uint32, error) {
	if p := s.preparedRemote; p != nil {
		if item, ok := p.items[file]; ok {
			return item.vertices, item.indices, item.err
		}
	}

	b, err := s.Arc.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	obj, err := world.Parse3DO(b)
	if err != nil {
		return nil, nil, err
	}
	vertices := make([]render.Vertex, len(obj.Vertices))
	for i, v := range obj.Vertices {
		vertices[i] = render.Vertex{Pos: render.V3(v.Pos), Normal: render.V3(v.Normal), UV: v.UV}
	}
	indices := make([]uint32, 0, len(obj.Faces)*3)
	for _, f := range obj.Faces {
		if int(f[0]) < len(vertices) && int(f[1]) < len(vertices) && int(f[2]) < len(vertices) {
			indices = append(indices, uint32(f[0]), uint32(f[1]), uint32(f[2]))
		}
	}
	return vertices, indices, nil
}

type HeldItemGeometry struct {
	Type     uint8
	Shield   bool
	Glow     int32
	Vertices []render.Vertex
	Indices  []uint32
	Texture  string
	Bindings []ItemAttachment
	Cutout   bool
}

type ItemAttachment struct {
	Bone  int
	Extra render.M4
}

// HeldItem reads the same mesh, material and bone attachments used by GX.
func (s *Assets) HeldItem(prefix string, typ, index uint8, shield bool) (HeldItemGeometry, error) {
	mesh, texture, table, record, err := s.itemRecord(typ, index)
	if err != nil {
		return HeldItemGeometry{}, err
	}
	vertices, indices, err := s.readItemGeometry(mesh)
	if err != nil {
		return HeldItemGeometry{}, err
	}
	return HeldItemGeometry{Vertices: vertices, Indices: indices, Texture: texture,
		Cutout: record.AlphaTest(), Type: typ, Shield: shield, Glow: record.Glow, Bindings: itemBindings(prefix, typ, shield, table, record)}, nil
}

func (s *Assets) itemPart(typ, index uint8) (*Part, *model.ITM, *model.ItemModel, error) {
	mesh, texture, table, rec, err := s.itemRecord(typ, index)
	if err != nil {
		return nil, nil, nil, err
	}
	key := fmt.Sprintf("%s:%s:%t", mesh, texture, rec.AlphaTest())
	if p := s.itemParts[key]; p != nil {
		return p, table, rec, nil
	}
	vertices, indices, err := s.readItemGeometry(mesh)
	if err != nil {
		return nil, nil, nil, err
	}
	p := itemBounds(vertices)
	p.Mesh, p.Tex = s.newMesh(vertices, indices), s.modelTexture(texture)
	s.itemParts[key] = p
	return p, table, rec, nil
}

func itemBounds(vertices []render.Vertex) *Part {
	p := &Part{}
	if len(vertices) > 0 {
		p.boundMin, p.boundMax, p.bounded = vertices[0].Pos, vertices[0].Pos, true
		for _, vertex := range vertices[1:] {
			for axis := range 3 {
				p.boundMin[axis] = min(p.boundMin[axis], vertex.Pos[axis])
				p.boundMax[axis] = max(p.boundMax[axis], vertex.Pos[axis])
			}
		}
	}
	return p
}

func (c *Character) attachItem(typ, index uint8, shield bool, enchant uint8) {
	if typ == 0 {
		return
	}
	part, table, record, err := c.assets.itemPart(typ, index)
	if err != nil {
		c.assets.Missing[err.Error()] = true
		return
	}
	for _, binding := range itemBindings(c.prefix, typ, shield, table, record) {
		c.attachments = append(c.attachments, attachment{part: part, bone: binding.Bone, extra: binding.Extra,
			cut: record.AlphaTest(), enchant: c.newWeaponEnchant(typ, enchant), glow: c.assets.itemGlow(typ, record.Glow)})
	}
}

func itemBindings(prefix string, typ uint8, shield bool, table *model.ITM, record *model.ItemModel) []ItemAttachment {
	bones, ok := itemBones[prefix]
	if !ok {
		return nil
	}
	base := itemBaseType(typ)
	count := 1
	if base == 5 || base == 15 {
		count = 2
	}
	bindings := make([]ItemAttachment, 0, count)
	for i := 0; i < count; i++ {
		bone, extra := itemAttachmentBinding(prefix, base, shield, i == 1)
		if table.Signature == "IT2" {
			binding := record.Bindings[bones[3]][i]
			bone = int(binding.Bone)
			extra = render.QuatMatrix(binding.Rotation, binding.Position)
		}
		bindings = append(bindings, ItemAttachment{Bone: bone, Extra: extra})
	}
	return bindings
}

// WeaponVisual represents one independently budgeted enchantment or glow.
type WeaponVisual struct{ hidden *bool }

func (v WeaponVisual) Show() { *v.hidden = false }

// LimitWeaponVisuals hides remote weapon visuals until their camera budget
// selects them. The owner calls this only for remote actors.
func (c *Character) LimitWeaponVisuals(offer func(WeaponVisual)) {
	for i := range c.attachments {
		a := &c.attachments[i]
		a.hideEnchant, a.hideGlow = true, true
		if c.Hidden || c.Concealed || c.Mounted || c.CorpseFade >= 1 ||
			(i == 0 && c.hiddenWeaponAction != 0 && c.hiddenWeaponAction == c.ActionID()) ||
			a.bone < 0 || a.bone >= len(c.lastFinals) {
			continue
		}
		if a.enchant != nil {
			offer(WeaponVisual{&a.hideEnchant})
		}
		if a.glow != nil {
			offer(WeaponVisual{&a.hideGlow})
		}
	}
}

func (c *Character) drawAttachments(s *render.Scene3D, finals []render.M4) {
	if len(c.attachments) == 0 {
		return
	}
	s.Begin()
	for i, a := range c.attachments {
		if i == 0 && c.hiddenWeaponAction != 0 && c.hiddenWeaponAction == c.ActionID() {
			continue
		}
		if a.bone < 0 || a.bone >= len(finals) {
			continue
		}
		matrix := a.extra.Mul(finals[a.bone]).Mul(c.World)
		ref := float32(-1)
		if a.cut {
			ref = 0.5
		}
		if c.Concealed {
			s.DrawModelFaded(a.part.Mesh, a.part.Tex, matrix, ref, c.ConcealmentOpacity())
		} else {
			s.DrawEquipment(a.part.Mesh, a.part.Tex, matrix, ref, a.part.Alpha)
		}
	}
	if c.Concealed {
		return
	}
	for i := range c.attachments {
		a := &c.attachments[i]
		if i == 0 && c.hiddenWeaponAction != 0 && c.hiddenWeaponAction == c.ActionID() {
			continue
		}
		if a.enchant != nil && !a.hideEnchant && a.bone >= 0 && a.bone < len(finals) {
			c.drawWeaponEnchant(s, a, a.extra.Mul(finals[a.bone]).Mul(c.World))
		}
		if a.glow != nil && !a.hideGlow && a.bone >= 0 && a.bone < len(finals) && !s.Shadow && !s.HideWeaponEffects {
			c.updateWeaponGlow(a, a.extra.Mul(finals[a.bone]).Mul(c.World))
			a.glow.Draw(s)
		}
	}
	if !s.UsesDX11() && !s.UsesVulkan() {
		gl.DepthMask(true)
		gl.Disable(gl.BLEND)
	}
}

func (c *Character) updateWeaponGlow(a *attachment, matrix render.M4) {
	a.glow.setItemGlowTransform(matrix)
	// Advance once per animation update, never once per camera pass.
	a.glow.Update(float32(c.enchantTime - a.glowTime))
	a.glowTime = c.enchantTime
}

// Phoenix's wield profiles, checked against native rigid attachment columns.
// The fourth itemBones value is the IT2 archetype, not a secondary bone.
func itemAttachmentBinding(prefix string, base uint8, shield, secondary bool) (int, render.M4) {
	bones := itemBones[prefix]
	bone, extra := bones[0], render.Identity()
	if base == 13 || base == 14 {
		bone = bones[1]
	}
	if shield {
		bone = bones[2]
	}
	reverse := base == 9
	if secondary {
		bone = bones[1]
		reverse = strings.HasPrefix(prefix, "hu") || strings.HasPrefix(prefix, "de")
	}
	if reverse {
		extra[0], extra[5], extra[12] = -1, -1, .04
	}
	return bone, extra
}

func (c *Character) PrimaryWeaponPart() *Part {
	if c == nil || len(c.attachments) == 0 {
		return nil
	}
	return c.attachments[0].part
}
func (c *Character) PrimaryWeaponMatrix() (render.M4, bool) {
	if c == nil {
		return render.M4{}, false
	}
	var binding ItemAttachment
	if c.portableWeapon != nil {
		binding = *c.portableWeapon
	} else if len(c.attachments) > 0 {
		a := c.attachments[0]
		binding = ItemAttachment{Bone: a.bone, Extra: a.extra}
	} else {
		return render.M4{}, false
	}
	f := c.finals()
	if binding.Bone < 0 || binding.Bone >= len(f) {
		return render.M4{}, false
	}
	return binding.Extra.Mul(f[binding.Bone]).Mul(c.World), true
}
func (c *Character) ThrownWeaponHidden() bool {
	return c.hiddenWeaponAction != 0 && c.hiddenWeaponAction == c.ActionID()
}

func (c *Character) HideThrownWeapon(action uint64) { c.hiddenWeaponAction = action }
func (c *Character) RestoreThrownWeapon(action uint64) {
	if c != nil && c.hiddenWeaponAction == action {
		c.hiddenWeaponAction = 0
	}
}
