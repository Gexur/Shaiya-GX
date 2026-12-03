// Package app wires the screens, the network session and the game state.
// Everything here runs on the main thread; network calls run in goroutines
// and post their results back through App.post.
package app

import (
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/audio"
	"github.com/Spelunkern/Shaiya-GX/internal/clientlog"
	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/data/cash"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/data/text"
	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/session"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type Config struct {
	DisplayModes       func() []platform.DisplayMode
	CurrentDisplayMode func() platform.DisplayMode
	ApplyDisplayMode   func(platform.DisplayMode, platform.ScreenMode) error
	FixedFullscreen    bool // fullscreen cannot change the resolution
	SetVSync           func(bool)
	OverrideDisplay    bool
	RememberLayout     bool
	ParityCapture      bool
	VulkanFrame        *vulkan.Frame
	DX11               *DX11Config
	WorldMips          img.MipReference
	Volume             float64
	LoginAddr          string
	WorldPort          int
	Version            uint32
}

type screen int

const (
	screenLogin screen = iota
	screenServers
	screenCharacters
	screenWorld
)

type App struct {
	teleportDeparture                   teleportDeparture
	teleportArrivalEcho                 proto.MapPosition
	gmMapArrival                        gmClickArrival
	editorPreview                       bool
	editorObjectHidden                  bool
	hiddenBoxVertices                   []render.DebugLineVertex
	editorBrushPoint                    render.V3
	editorBrushRadius                   float32
	editorBrushHit                      bool
	editorRegionKind, editorRegionIndex int
	editorPortalBox                     *world.Box
	editorActors                        layoutActors
	editorEffect                        *scene.Effect
	editorEffectVisible                 bool
	editorObjectPoints                  []render.V3
	editorObjectModel                   *scene.Model
	editorObjectVani                    *scene.LayoutVaniPreview
	editorObjectDungeon                 *scene.LayoutDungeonPreview
	editorObjectMani                    world.Mani
	editorObjectTransforms              []render.M4
	editorLabelText                     text.SysMsg
	editorFPSStart                      time.Time
	editorFPSFrames, editorFPS          int
	tooltipContent

	showCatalogIDs                      bool
	physicsClockAt                      time.Time
	collisionLines                      *render.DebugLines
	collisionVertices                   []render.DebugLineVertex
	missingInterfaces                   int
	forgeQuoteSerial                    uint32
	npcSkillDefs                        map[sdata.SkillKey]sdata.Skill
	chatBubbles                         []chatBubble
	quickPotions                        quickPotionView
	evolution                           evolutionView
	revolver                            revolverView
	mapLabels                           mapLabelView
	skillSoundEvents                    map[skillSoundKey]float64
	loading                             mapLoading
	entryPlayers                        map[uint32]*game.Entity
	loadingScreen                       *ui.LoadingScreen
	loadingRulesLoaded                  bool
	mapScreens                          map[uint16]string
	randomLoading                       []string
	appliedDisplay                      platform.DisplayMode
	appliedScreen                       platform.ScreenMode
	displayConfigured                   bool
	social                              socialView
	socialUI                            *ui.SocialPanel
	socialInviteUI                      *ui.Message
	appliedHideCloak, appliedHideHelmet bool
	combatNumbers                       []combatNumber
	buffLayout                          ui.BuffLayout
	gameMenu                            *ui.GameMenu
	menuOpen                            bool
	raidOnce                            bool
	raidReturn                          uint8
	menuConfirm                         *ui.Message
	relogMessage                        *ui.Message
	relog                               relogState
	menuIntent                          int
	menuPending                         bool
	menuDeadline                        float64
	deathUI                             *ui.DeathDialog
	guildConfirm                        *ui.Message
	unionConfirm                        *ui.Message // confirm before dismantling a raid
	guildVoteMessage                    *ui.Message
	learnConfirm                        *ui.Message
	learnKey                            sdata.SkillKey
	guildDuelMessage                    *ui.Message
	guildDuel                           guildDuelView
	guildCreateUI                       *ui.GuildCreateDialog
	guildUI                             *ui.GuildPanel
	guildDirectoryUI                    *ui.GuildDirectory
	guildHouseUI                        *ui.GuildHouseWindow
	npcTalkUI                           *ui.NPCTalk
	remoteBank                          bool // Warehouse Call: the warehouse window opened from its buff.
	uiHidden                            bool // F11 hides the whole world UI (DAT_007198c4 cleared).
	tipTexture                          *render.Texture
	guildPointUI                        *ui.GuildPointWindow
	house                               houseView
	guild                               guildView
	playerContext                       playerContext
	playerMenuUI                        *ui.PlayerMenu
	duelUI                              *ui.ExchangePanel
	duelMessage                         *ui.Message
	duel                                duelView
	performance                         performanceHUD
	deviceAPI                           string
	nameOrder                           []nameOrderEntry
	plateIcons                          []plateIcon
	revolverArt                         [len(ui.RevolverArt)]*render.Texture
	revolverArtReady                    bool
	bank                                warehouseView
	bankUI                              *ui.Warehouse
	blacksmithUI                        *ui.Blacksmith
	emblemUI                            *ui.EmblemWindow
	emblem                              emblemState
	drop                                itemDrop
	gateUI                              *ui.Gatekeeper
	gateConfirm                         *ui.Message
	teleportStone                       teleportStoneView
	recordedPoints                      *ui.RecordedPoints
	summonRune                          summonRuneView
	summonMessage                       *ui.Message
	gemConfirm                          *ui.Message
	appearanceConfirm                   *ui.Message
	party                               partyView
	partyUI                             *ui.PartyPanel
	partyMessage                        *ui.Message
	vehicleMessage                      *ui.Message
	windowDrag                          windowDrag
	sound                               *audio.Engine
	soundErrors                         map[string]bool
	mapAudio                            mapAudioState
	cfg                                 Config
	arc                                 *archive.Archive
	sprites                             *render.Sprites
	actionBar                           *ui.ActionBar
	inventoryUI                         *ui.Inventory
	inspectUI                           *ui.Inspect
	inspect                             inspectView
	statusUI                            *ui.Status
	marketUI                            *ui.Market
	personalMarketUI                    *ui.PersonalMarket
	auction                             auctionView
	auctionSequence                     uint64
	auctionUI                           auctionWidgets
	auctionHover                        *proto.AuctionRow
	auctionConfirm                      *ui.Message
	marketConfirm                       *ui.Message
	pvpRewardUI                         *ui.PvPRewardPanel
	pvpRewardMessage                    *ui.Message
	pvpReward                           pvpRewardView
	mallUI                              *ui.Mall
	mallConfirm                         *ui.Message
	mall                                mallView
	quantityUI                          *ui.Quantity
	appearanceUI                        *ui.AppearanceEditor
	appearanceEdit                      *appearanceEdit
	skillBook                           *ui.SkillBook
	factionUI                           *ui.FactionScreen
	accountMessage                      *ui.Message
	account                             accountAction
	rename                              characterRename
	renameMessage                       *ui.Message
	playerFeedback                      []playerFeedback
	characterSlotFile                   string
	restoreCharacterSlot                bool
	factionDeadline                     float64
	hud                                 *ui.HUD
	minimap                             *ui.Minimap
	bottom                              *ui.BottomBar
	subActionsUI                        *ui.SubActions
	subActionsOpen                      bool
	font                                *ui.Font
	tooltipComparison                   tooltipContent
	tooltipFont                         *ui.Font
	tooltipHeadingFont                  *ui.Font
	chatTextFont                        *ui.Font
	chatCache                           []game.ChatLine
	chatEntries                         []ui.ChatEntry
	chatFilter                          *text.WordFilter
	chatFilterApplied                   bool
	msg                                 text.SysMsg
	white                               *render.Texture
	cache                               map[string]*render.Texture
	uploadUI                            func(img.Texture) (*render.Texture, error)
	assets                              *scene.Assets
	loadMap                             func(uint16) (*scene.World, error)
	portraitCapture                     func(scene.Appearance, render.M4, render.M4) (*render.Texture, error)
	scene3d                             *render.Scene3D
	frameTarget                         *render.WaterTarget
	sceneGlow                           *render.SceneGlow
	sceneGlowFailed                     bool
	msaaTarget                          *render.MSAATarget
	scaledTarget                        *render.ScaledTarget
	scaledFailed                        bool
	aaSamples                           []int
	msaaFailed                          bool
	menuShadow                          *render.ShadowMap
	menuShadowAttempted                 bool
	frameWidth, frameHeight             int
	physW, physH                        int // framebuffer size; the UI may work in a smaller-scale virtual window
	worlds                              map[string]*scene.World
	skinner                             *render.Skinner
	items                               map[sdata.ItemKey]*sdata.Item
	mallCatalog                         []cash.Product
	blessingBannerUntil                 float64
	blessingFeedbackActive              bool
	screenNotices                       []screenNotice
	actor                               *scene.Character
	actorID                             uint32
	actorAppearance                     scene.Appearance
	createActor                         *scene.Character
	createAppearance                    scene.Appearance
	createDeadline                      float64
	login3                              *scene.LoginScene
	login3Failed                        bool
	wv                                  *worldView
	dungeonMinimaps                     dungeonMinimapData
	hoverPicking                        bool
	hoveredMob                          uint32
	hoveredMobX, hoveredMobY            int
	lastMouseX                          int
	lastMouseY                          int

	screen   screen
	login    *ui.Login
	servers  *ui.ServerList
	chars    *ui.CharSelect
	create   *ui.Creation
	creating bool

	chatOpen                  bool
	chatInput                 ui.TextField
	chatCaret, recipientCaret ui.ChatCaret
	chatRecipientIndex        int
	chatUI                    *ui.ChatPanel
	chatHistory               []string
	chatHistoryIndex          int
	chatDraft                 string
	chatItems                 []chatItemDraft

	npcDefs           map[sdata.NPCKey]sdata.NPC
	questDefs         []sdata.Quest
	questDataLoaded   bool
	questMapCache     questMarkerCache
	questStartedAt    map[uint16]time.Time
	questSnapshotAt   map[uint16]time.Time
	questUI           *ui.QuestLog
	questTrackerUI    *ui.QuestTracker
	questTracker      questTrackerView
	questConfirm      *ui.Message
	questItemOffer    itemQuestOffer
	questRewardQuest  sdata.Quest
	questItemLinks    map[sdata.ItemKey]sdata.QuestItemLinks
	questLog          questLogView
	exchangeUI        *ui.ExchangePanel
	exchangeMoney     *ui.ExchangeMoney
	marketPrice       *ui.ExchangeMoney
	exchangeInvite    *ui.Message
	exchange          exchangeView
	npcQuestUI        *ui.NPCQuest
	npcQuest          npcQuestView
	shop              shopView
	personalMarket    personalMarketView
	nextActorSweep    float64
	blacksmith        blacksmithView
	gate              gatekeeperView
	vehicle           vehicleView
	gemLink           gemLinkView
	gemRemove         gemRemoveView
	enchant           enchantView
	compose           composeView
	attackVariant     uint8
	combatNotice      string
	combatNoticeUntil float64
	inventory         inventoryView
	status            statusView
	skills            skillsView
	buffs             buffsView
	targetEffects     targetEffectsView
	skillDefs         map[sdata.SkillKey]sdata.Skill

	sess  *session.Login
	world *session.World
	state *game.State

	clock    float64
	oxygenAt float64
	frameDT  float64

	connection *connectionAttempt
	Quit       bool
}

func New(cfg Config, arc *archive.Archive) (*App, error) {
	a := &App{cfg: cfg, arc: arc, cache: map[string]*render.Texture{},
		assets: scene.NewAssets(arc), worlds: map[string]*scene.World{}}
	initialized := false
	if cfg.DX11 != nil {
		dx := cfg.DX11
		a.uploadUI = dx.UploadUI
		a.assets = dx.Assets(arc)
		a.scene3d, a.skinner, a.sprites = dx.Scene, dx.Skinner, dx.Sprites
		a.deviceAPI = "Direct3D 11"
		a.performance.adapter = systemInfoItem{vendorIcon(dx.Adapter), dx.Adapter}
		defer func() {
			if !initialized {
				a.cfg.RememberLayout = false
				a.Close()
			}
		}()
	} else if cfg.VulkanFrame != nil {
		device := cfg.VulkanFrame.Device()
		a.uploadUI = func(source img.Texture) (*render.Texture, error) {
			return render.UploadVulkanSprite(device, source)
		}
		a.assets = scene.NewVulkanAssets(arc, cfg.VulkanFrame.Device(), cfg.WorldMips)
		a.scene3d = render.NewVulkanScene3D(cfg.VulkanFrame)
		a.performance.native = cfg.VulkanFrame
		a.deviceAPI = "Vulkan 1.3"
		a.performance.adapter = systemInfoItem{vendorIcon(cfg.VulkanFrame.Device().Name()), cfg.VulkanFrame.Device().Name()}
		if !cfg.ParityCapture {
			cfg.VulkanFrame.EnableTiming()
		}
		a.skinner = render.NewVulkanSkinner()
		a.sprites = render.NewVulkanSprites(8192, cfg.VulkanFrame)
		defer func() {
			if !initialized {
				a.cfg.RememberLayout = false
				a.Close()
			}
		}()
	}
	if cfg.ParityCapture {
		a.assets.SeedPreviewEffects(1)
	}
	var err error
	if cfg.DX11 == nil && cfg.VulkanFrame == nil {
		if a.scene3d, err = render.NewScene3D(); err != nil {
			return nil, err
		}
		if a.skinner, err = render.NewSkinner(); err != nil {
			return nil, err
		}
		if a.sprites, err = render.NewSprites(8192); err != nil {
			return nil, err
		}
	}
	fonts, err := ui.LoadFontSource(arc.ReadFile)
	if err != nil {
		return nil, err
	}
	if a.font, err = fonts.LoadWithUpload(13, a.uploadInterfaceTexture); err != nil {
		return nil, err
	}
	if a.tooltipFont, err = fonts.LoadWithUpload(14, a.uploadInterfaceTexture); err != nil {
		return nil, err
	}
	if a.tooltipHeadingFont, err = fonts.LoadEmphasisWithUpload(14, a.uploadInterfaceTexture); err != nil {
		return nil, err
	}

	// Chat is larger than the 13px UI cell.
	if a.chatTextFont, err = fonts.LoadWithUpload(17, a.uploadInterfaceTexture); err != nil {
		return nil, err
	}
	a.chatTextFont.SetBorder(.5)

	if b, err := arc.ReadFile("sysmsg-uni.txt"); err == nil {
		a.msg = text.ParseSysMsg(b)
	} else {
		a.msg = text.SysMsg{}
	}
	ui.SetText(a.msg.Lookup)
	if b, err := arc.ReadFile("Filter.INI"); err == nil {
		a.chatFilter = text.ParseWordFilter(b)
	}
	a.white, err = a.uploadInterfaceTexture(img.Texture{RGBA: &img.RGBA{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}})
	if err != nil {
		return nil, err
	}
	if a.login, err = ui.NewLogin(a); err != nil {
		return nil, err
	}
	if a.servers, err = ui.NewServerList(a, a.msg, a.white); err != nil {
		return nil, err
	}
	if a.chars, err = ui.NewCharSelect(a, a.msg); err != nil {
		return nil, err
	}
	if a.create, err = ui.NewCharCreate(a, a.msg); err != nil {
		return nil, err
	}
	if a.renameMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.accountMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.deathUI, err = ui.NewDeathDialog(a); err != nil {
		return nil, err
	}
	if a.hud, err = ui.NewHUD(a); err != nil {
		return nil, err
	}
	if a.hud.NumberFont, err = fonts.LoadWithUpload(12, a.uploadInterfaceTexture); err != nil {
		return nil, err
	}
	if a.minimap, err = ui.NewMinimap(a); err != nil {
		return nil, err
	}
	if a.bottom, err = ui.NewBottomBar(a); err != nil {
		return nil, err
	}
	if a.gameMenu, err = ui.NewGameMenu(a); err != nil {
		return nil, err
	}
	if cfg.DisplayModes != nil {
		a.gameMenu.SetDisplayModes(cfg.DisplayModes())
	}
	if cfg.VulkanFrame != nil {
		a.aaSamples = cfg.VulkanFrame.SupportedMSAASamples()
	} else if cfg.DX11 == nil {
		a.aaSamples = render.SupportedMSAASamples()
	}
	if a.relogMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.menuConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.subActionsUI, err = ui.NewSubActions(a); err != nil {
		return nil, err
	}
	if a.chatUI, err = ui.NewChatPanel(a); err != nil {
		return nil, err
	}
	if a.playerMenuUI, err = ui.NewPlayerMenu(a); err != nil {
		return nil, err
	}
	var actionBarPlus *render.Texture
	if _, ok := a.arc.Lookup("interface/main_slot_plus.png"); ok {
		actionBarPlus, _ = a.Interface("main_slot_plus.png")
	}
	if a.actionBar, err = ui.NewActionBar(a, actionBarPlus); err != nil {
		return nil, err
	}
	if a.inventoryUI, err = ui.NewInventory(a); err != nil {
		return nil, err
	}
	a.inventoryUI.DockOrigin = a.inventoryDockOrigin
	if art := a.OptionalInterface("inspect.png"); art != nil {
		if a.inspectUI, err = ui.NewInspect(a, art); err != nil {
			return nil, err
		}
	}
	if a.duelUI, err = ui.NewDuelPanel(a); err != nil {
		return nil, err
	}
	if a.duelMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.guildConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.unionConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.auctionConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.marketConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.learnConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.guildVoteMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.guildDuelMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.guildCreateUI, err = ui.NewGuildCreateDialog(a); err != nil {
		return nil, err
	}
	if a.guildUI, err = ui.NewGuildPanel(a); err != nil {
		return nil, err
	}
	if a.socialUI, err = ui.NewSocialPanel(a); err != nil {
		return nil, err
	}
	if a.socialInviteUI, err = ui.NewMessage(a); err != nil {
		return nil, err
	}

	if a.guildDirectoryUI, err = ui.NewGuildDirectory(a); err != nil {
		return nil, err
	}
	if a.guildCreateUI != nil && a.guildDirectoryUI != nil {
		a.guildCreateUI.Anchor = func(w, h int) (int, int) {
			x, y := a.guildDirectoryUI.Origin(w, h)
			return x + 0xa0, y + 0x8c
		}
	}

	if a.npcTalkUI, err = ui.NewNPCTalk(a); err != nil {
		return nil, err
	}
	if a.guildHouseUI, err = ui.NewGuildHouseWindow(a); err != nil {
		return nil, err
	}
	if a.guildPointUI, err = ui.NewGuildPointWindow(a); err != nil {
		return nil, err
	}
	if a.exchangeUI, err = ui.NewExchangePanel(a); err != nil {
		return nil, err
	}
	if a.exchangeMoney, err = ui.NewExchangeMoney(a); err != nil {
		return nil, err
	}
	if a.marketPrice, err = ui.NewMarketPrice(a); err != nil {
		return nil, err
	}
	if a.exchangeInvite, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.questUI, err = ui.NewQuestLog(a); err != nil {
		return nil, err
	}
	if a.questTrackerUI, err = ui.NewQuestTracker(a, a.OptionalInterface("quest_mini.png")); err != nil {
		return nil, err
	}
	if a.npcQuestUI, err = ui.NewNPCQuest(a); err != nil {
		return nil, err
	}
	if a.questConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.gateUI, err = ui.NewGatekeeper(a); err != nil {
		return nil, err
	}
	if a.gateConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.summonMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	a.summonMessage.Movable = true
	if a.emblemUI, err = ui.NewEmblemWindow(a); err != nil {
		return nil, err
	}
	if a.blacksmithUI, err = ui.NewBlacksmith(a); err != nil {
		return nil, err
	}
	if a.appearanceConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.gemConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.bankUI, err = ui.NewWarehouse(a); err != nil {
		return nil, err
	}
	if a.statusUI, err = ui.NewStatus(a); err != nil {
		return nil, err
	}
	if a.marketUI, err = ui.NewMarket(a); err != nil {
		return nil, err
	}
	a.marketUI.MerchantOrigin = a.merchantOrigin
	if a.personalMarketUI, err = ui.NewPersonalMarket(a); err != nil {
		return nil, err
	}
	if a.pvpRewardUI, err = ui.NewPvPRewardPanel(a); err != nil {
		return nil, err
	}
	if a.pvpRewardMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.mallUI, err = ui.NewMall(a, a.white); err != nil {
		return nil, err
	}
	if a.mallConfirm, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.quantityUI, err = ui.NewQuantity(a); err != nil {
		return nil, err
	}
	if a.appearanceUI, err = ui.NewAppearanceEditor(a); err != nil {
		return nil, err
	}
	if a.partyUI, err = ui.NewPartyPanel(a); err != nil {
		return nil, err
	}
	if a.vehicleMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.partyMessage, err = ui.NewMessage(a); err != nil {
		return nil, err
	}
	if a.skillBook, err = ui.NewSkillBook(a); err != nil {
		return nil, err
	}
	if a.factionUI, err = ui.NewFaction(a, a.msg); err != nil {
		return nil, err
	}
	if cfg.Volume > 0 {
		a.sound, err = audio.New(arc.ReadFile, cfg.Volume)
		if err != nil {
			log.Printf("audio unavailable: %v", err)
		}
		a.soundErrors = map[string]bool{}
	}
	a.loadingScreen = ui.NewLoadingScreen(a)
	if !cfg.ParityCapture {
		a.loadSavedID()
	}
	a.gameMenu.FixedFullscreen = cfg.FixedFullscreen
	a.loadUILayout()
	a.loadClientSettings()
	if a.gameMenu.Settings.DisplayMode == (platform.DisplayMode{}) && cfg.CurrentDisplayMode != nil {
		a.gameMenu.SetCurrentDisplayMode(cfg.CurrentDisplayMode())
	}
	a.applyClientSettings()
	if a.missingInterfaces > 0 {
		a.login.Message = "Interface resources missing or damaged. See diagnostic log."
	}
	initialized = true
	return a, nil
}

// OptionalInterface allows interface panels to work with older data packs.
func (a *App) OptionalInterface(name string) *render.Texture {
	if _, ok := a.arc.Lookup("interface/" + name); !ok {
		return nil
	}
	t, _ := a.Interface(name)
	return t
}

// Interface implements ui.Textures: data/interface/<name>, cached.
func (a *App) Interface(name string) (*render.Texture, error) {
	key := strings.ToLower(name)
	if t, ok := a.cache[key]; ok {
		return t, nil
	}
	tex, err := a.loadInterfaceTexture(name)
	if err == nil {
		a.cache[key] = tex
	}
	return tex, err
}

// loadInterfaceTexture uploads artwork for callers that manage its lifetime.
func (a *App) loadInterfaceTexture(name string) (*render.Texture, error) {
	b, err := a.arc.ReadFile("interface/" + name)
	var t img.Texture
	if err == nil {
		t, err = img.DecodeResource("interface/"+name, b)
	}
	if err != nil {
		// Interface artwork is presentation, never authoritative game data.
		// Cache a visible substitute so an absent atlas cannot prevent startup
		// or flood the log on every frame. Keep normal control hit regions.
		clientlog.Warnf("interface/%s: %v; using placeholder", name, err)
		a.missingInterfaces++
		t = missingInterfaceTexture()
	}
	tex, err := a.uploadInterfaceTexture(t)
	if err != nil {
		return nil, fmt.Errorf("upload interface/%s: %w", name, err)
	}
	return tex, nil
}

func (a *App) uploadInterfaceTexture(texture img.Texture) (*render.Texture, error) {
	if a.uploadUI != nil {
		return a.uploadUI(texture)
	}
	return render.Upload(texture), nil
}

// Update runs one frame of logic.
func (a *App) Update(in *platform.Input, w, h int, dt float64) {
	input := *in
	input.WindowClosed = a.playWindowSound
	in = &input
	started := time.Now()
	defer func() { a.performance.updateCPU = time.Since(started) }()
	a.frameDT = dt
	a.skills.heldActions = 0
	a.pollConnection()
	a.pumpWorld()
	if a.teleportDeparture.packet != nil {
		a.updateTeleportDeparture(dt)
		a.clock += dt
		a.updateAudio()
		return
	}
	if a.state != nil {
		a.state.Blessing.Advance(dt)
	}
	loading := a.updateMapLoading()
	a.updatePendingNumbers()
	a.updateAudio()
	a.updateActorSweep()
	if loading {
		a.clock += dt
		return
	}
	// Below the 1024x768 design the whole UI shrinks in proportion: it works in
	// a virtual window of the design size and the pointer is converted to it.
	a.physW, a.physH = w, h
	if scale := a.uiScale(w, h); scale < 1 {
		virtual := *in
		virtual.MouseX, virtual.MouseY = int(float64(in.MouseX)/scale), int(float64(in.MouseY)/scale)
		if a.screen != screenWorld {
			virtual.MouseDX, virtual.MouseDY = in.MouseDX/scale, in.MouseDY/scale
		}
		in, w, h = &virtual, int(math.Round(float64(w)/scale)), int(math.Round(float64(h)/scale))
	}
	switch a.screen {
	case screenLogin:
		if a.updateAccountMessage(in, w, h) {
			break
		}
		switch a.login.Update(in, w, h, dt) {
		case ui.LoginSubmit:
			a.playUISound("ui_login001.ogg") // native 0x4bc4a0: submitting the login
			a.submitLogin()
		case ui.LoginQuit:
			a.Quit = true
		}
	case screenServers:
		switch a.servers.Update(in, w, h, dt) {
		case ui.ServerConnect:
			a.playUI()
			a.connectWorld()
		case ui.ServerBack:
			a.playUI()
			a.backToLogin("")
		}
	case screenCharacters, screenWorld:
		a.updateCharacters(in, w, h, dt)
	}
}

// SetVulkanFrame selects the retired slot for the next Draw.
func (a *App) SetVulkanFrame(frame *vulkan.Frame, slot int) {
	a.cfg.VulkanFrame = frame
	a.scene3d.SetVulkanFrame(frame, slot)
	a.sprites.SetVulkanFrame(frame)
	a.performance.native = frame
	if !a.cfg.ParityCapture {
		frame.EnableTiming()
	}
}

func (a *App) Draw(w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	if frame := a.cfg.VulkanFrame; frame != nil {
		frame.Reset()
		frame.SetDepthClear(0)
		settings := a.clientSettings()
		glow := settings.Glow
		if a.loading.active {
			glow = 0
		}
		frame.SetPostProcess(glow, settings.Brightness)
		sw, sh := scaledSize(w, h, settings.Details)
		if err := frame.SetSceneSize(sw, sh); err != nil {
			frame.RecordError(err)
			return
		}
		samples := 1
		if settings.AntiAliasing {
			samples = sceneSampleCount(a.aaSamples)
		}
		if err := frame.SetMSAA(samples); err != nil {
			frame.RecordError(err)
			return
		}
		a.scene3d.SetReverseDepth(true)
		a.drawFrame(w, h)
		frame.RecordError(a.assets.RenderError())
		return
	}
	if a.frameWidth != w || a.frameHeight != h {
		if a.frameTarget != nil {
			a.frameTarget.Delete()
		}
		// Keep the direct-render fallback at this size if allocation fails.
		a.frameWidth, a.frameHeight = w, h
		var err error
		a.frameTarget, err = render.NewWaterTarget(w, h)
		if err != nil {
			clientlog.Warnf("frame target: %v", err)
		}
	}
	if a.frameTarget == nil {
		a.drawFrame(w, h)
		return
	}
	previousDepth := a.scene3d.ReverseDepth
	a.scene3d.SetReverseDepth(true)
	defer a.scene3d.SetReverseDepth(previousDepth)
	a.frameTarget.Capture(render.V3{}, func() { a.drawFrame(w, h) })
	a.frameTarget.PresentBrightness(a.clientSettings().Brightness)
}

func (a *App) applySceneGlow() {
	if a.scene3d.ReverseDepth && !a.sceneGlowFailed {
		if a.sceneGlow == nil {
			var err error
			a.sceneGlow, err = render.NewSceneGlow()
			if err != nil {
				clientlog.Warnf("default scene glow: %v", err)
				a.sceneGlowFailed = true
			}
		}
		if a.sceneGlow != nil {
			a.sceneGlow.Level = a.clientSettings().Glow
			if err := a.sceneGlow.Apply(); err != nil {
				clientlog.Warnf("default scene glow: %v", err)
				a.sceneGlowFailed = true
			}
		}
	}
}

func (a *App) drawFrame(w, h int) error {
	a.sprites.InvalidateNameDepth()
	native := a.scene3d.UsesVulkan()
	openGL := !native && !a.scene3d.UsesDX11()
	if openGL {
		restoreAlpha := render.KeepSceneAlphaOpaque()
		defer restoreAlpha()
		if a.performance.meter == nil {
			a.performance.meter = render.NewFrameMeter()
		}
		a.performance.meter.Begin()
	}
	if !a.scene3d.UsesDX11() {
		a.performance.sample(a.frameDT)
	}
	render.ResetDrawCalls()
	started := time.Now()
	defer func() {
		if openGL {
			a.performance.meter.End()
		}
		a.performance.drawCPU = time.Since(started)
	}()
	if a.loading.active && !a.loading.started {
		a.drawMapLoading(w, h)
		return nil
	}
	var msaa *render.MSAATarget
	var scaled *render.ScaledTarget
	sw, sh := w, h
	dx11Offscreen := false
	if native {
		sw, sh = a.cfg.VulkanFrame.SceneSize()
	} else if openGL {
		scaled = a.beginSceneScale(w, h)
		if scaled != nil {
			sw, sh = scaledSize(w, h, a.clientSettings().Details)
		}
		msaa = a.beginSceneAntialias(sw, sh)
	} else {
		settings := a.clientSettings()
		sw, sh = scaledSize(w, h, settings.Details)
		samples := 1
		if settings.AntiAliasing {
			samples = a.cfg.DX11.SceneSamples
		}
		dx11Offscreen = sw != w || sh != h || samples > 1
		if dx11Offscreen {
			if err := a.cfg.DX11.BeginScene(sw, sh, samples); err != nil {
				return err
			}
		}
	}
	if a.screen == screenLogin || a.screen == screenServers {
		if ls := a.loginBackdrop(); ls != nil {
			ls.Update(a.frameDT)
			ls.Draw(a.scene3d, projectionAspect(sw, sh))
		}
	}
	if a.screen == screenWorld {
		a.drawWorldView(sw, sh)
	}
	if a.screen == screenCharacters && a.state != nil && (a.state.Phase == game.PhaseCharSelect || a.state.Phase == game.PhaseLoading) {
		fury := a.state.Faction.Faction == 1
		if a.creating {
			a.drawCreation(sw, sh)
		} else {
			a.drawWorld(a.selectWorld(fury), selectEye, selectTarget, sw, sh)
		}
	}
	// Resolve before the loading screen so it never draws into the MSAA target.
	if openGL {
		a.endSceneAntialias(msaa)
		if scaled != nil {
			scaled.Resolve()
		}
	}
	if dx11Offscreen {
		if err := a.cfg.DX11.EndScene(); err != nil {
			return err
		}
	}
	if a.loading.active {
		a.drawMapLoading(w, h)
		return nil
	}
	if openGL {
		a.applySceneGlow()
	} else if a.scene3d.UsesDX11() {
		a.scene3d.ApplyDX11Glow(a.clientSettings().Glow)
	}
	if a.editorPreview {
		render.SetUIScale(1)
		a.sprites.Begin(w, h)
		a.drawSunFlare(w, h)
		a.drawLayoutRegionNames(w, h)
		a.drawLayoutFPS(w)
		a.sprites.End()
		return nil
	}
	uiBefore := render.DrawCalls()
	a.drawInterface(w, h)
	if a.screen == screenWorld && a.wv != nil {
		a.wv.draws.UI = render.DrawCalls() - uiBefore
	}
	return nil
}

func (a *App) drawInterface(w, h int) {
	a.physW, a.physH = w, h
	render.SetUIScale(1)
	if scale := a.uiScale(w, h); scale < 1 {
		render.SetUIScale(scale)
		w, h = int(math.Round(float64(w)/scale)), int(math.Round(float64(h)/scale))
	}
	a.sprites.Begin(w, h)
	if a.screen == screenWorld {
		a.drawSunFlare(w, h)
	}
	switch a.screen {
	case screenLogin:
		a.login.Draw(a.sprites, a.font, w, h)
	case screenServers:
		a.login.DrawLogo(a.sprites, w, h)
		a.servers.Draw(a.sprites, a.font, w, h)
	case screenCharacters, screenWorld:
		a.drawCharacters(w, h)
	}
	if a.renameMessage != nil && a.screen == screenCharacters {
		a.drawCharacterRename(w, h)
	}
	if a.accountMessage != nil {
		a.accountMessage.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.partyMessage != nil {
		a.partyMessage.Draw(a.sprites, a.font, w, h)
		a.vehicleMessage.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.exchangeInvite != nil {
		a.exchangeInvite.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.auctionConfirm != nil {
		a.auctionConfirm.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.unionConfirm != nil {
		a.unionConfirm.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.guildConfirm != nil {
		a.guildConfirm.Draw(a.sprites, a.font, w, h)
		if a.socialInviteUI != nil {
			a.socialInviteUI.Draw(a.sprites, a.font, w, h)
		}
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.guildDuelMessage != nil {
		a.guildDuelMessage.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.duelMessage != nil {
		a.duelMessage.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.pvpRewardMessage != nil {
		a.pvpRewardMessage.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.guildCreateUI != nil {
		a.guildCreateUI.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.guildVoteMessage != nil {
		a.guildVoteMessage.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() && a.learnConfirm != nil {
		a.learnConfirm.Draw(a.sprites, a.font, w, h)
	}
	if a.screen == screenWorld && !a.worldUIHidden() {
		a.drawMallConfirm(w, h)
	}
	if !a.cfg.ParityCapture {
		a.drawPerformance(w)
	}
	a.sprites.End()
}

func (a *App) submitLogin() {
	id, pw := a.login.ID.Text, a.login.Password.Text
	if id == "" || pw == "" || a.login.Busy {
		return
	}
	a.login.Busy, a.login.Message = true, ""
	a.saveID()
	attempt := a.beginConnection()
	address := a.cfg.LoginAddr
	go func() {
		l, err := session.DialContext(attempt.ctx, address, id, pw)
		attempt.deliver(func() {
			a.login.Busy = false
			if err != nil {
				if _, rejected := err.(session.LoginError); !rejected {
					clientlog.Warnf("Login connection failed: %v", err)
				}
				a.showLoginError(a.loginMessage(err))
				return
			}
			a.sess = l
			a.login.Message, a.login.Password.Text = "", ""
			a.servers.Servers, a.servers.Selected = l.Servers, -1
			a.servers.Scroll = 0
			if len(l.Servers) > 0 {
				a.servers.Selected = 0
			}
			a.screen = screenServers
		}, func() {
			if l != nil {
				l.Close()
			}
		})
	}()
}

// backToLoginID is backToLogin with a SysMsg id (see tr).
func (a *App) backToLoginID(id int) { a.backToLogin(a.tr(id)) }

// tr is the SysMsg text for id: sysmsg-uni.txt first, then the embedded GX rows.
// User-visible text lives in those tables, never in code, so a language is
// one table.
func (a *App) tr(id int) string { return a.msg.Lookup(id) }

func (a *App) backToLogin(msg string) {
	a.teleportDeparture = teleportDeparture{}
	a.teleportArrivalEcho = proto.MapPosition{}
	a.gmMapArrival = gmClickArrival{}
	a.cancelConnection()
	a.clearMapLoading()
	a.menuOpen, a.menuPending = false, false
	a.targetEffects = targetEffectsView{}
	a.state = nil
	hadWorld := a.wv != nil
	a.releaseWorld()
	leavingRoster := a.screen == screenCharacters
	if leavingRoster {
		a.releaseMenuScenes()
	}
	if hadWorld || leavingRoster {
		a.sweepActorAssets(true)
	}
	if a.world != nil {
		a.world.Close()
		a.world = nil
	}
	a.uiHidden = false
	a.creating = false
	a.account = accountAction{}
	a.playerFeedback = a.playerFeedback[:0]
	if a.accountMessage != nil {
		a.accountMessage.Visible = false
	}
	a.rename = characterRename{}
	a.relog = relogState{}
	if a.relogMessage != nil {
		a.relogMessage.Visible = false
	}
	if a.renameMessage != nil {
		a.renameMessage.Visible = false
	}
	a.chatOpen = false
	a.chatItems = nil
	if a.factionUI != nil {
		a.factionUI.Reset()
	}
	a.inventory = inventoryView{}
	a.teleportStone = teleportStoneView{}
	a.summonRune = summonRuneView{}
	if a.summonMessage != nil {
		a.summonMessage.Visible = false
	}
	a.skills = skillsView{}
	a.status = statusView{}
	if a.statusUI != nil {
		a.statusUI.Clear()
	}
	a.shop = shopView{}
	a.personalMarket = personalMarketView{selected: -1, held: -1}
	a.auction = auctionView{}
	a.blacksmith = blacksmithView{}
	a.gate = gatekeeperView{}
	a.vehicle = vehicleView{}
	if a.vehicleMessage != nil {
		a.vehicleMessage.Visible = false
	}
	if a.gateConfirm != nil {
		a.gateConfirm.Visible = false
	}
	a.gemLink = gemLinkView{}
	a.gemRemove = gemRemoveView{}
	a.enchant = enchantView{}
	a.compose = composeView{}
	a.bank = warehouseView{}
	a.exchange = exchangeView{}
	a.duel = duelView{}
	if a.auctionConfirm != nil {
		a.auctionConfirm.Visible = false
	}
	if a.learnConfirm != nil {
		a.learnConfirm.Visible = false
	}
	if a.duelMessage != nil {
		a.duelMessage.Visible = false
	}
	if a.exchangeInvite != nil {
		a.exchangeInvite.Visible = false
	}
	a.npcQuest = npcQuestView{}
	a.screen = screenLogin
	a.login.Message = msg
	a.login.Focus = 1
}

func (a *App) connectWorld() {
	if a.servers.Busy || a.sess == nil || a.servers.Selected < 0 || a.servers.Selected >= len(a.servers.Servers) {
		return
	}
	sv := a.servers.Servers[a.servers.Selected]
	a.servers.Busy = true
	l := a.sess
	version, port := a.cfg.Version, a.cfg.WorldPort
	attempt := a.beginConnection()
	go func() {
		ip, err := l.SelectServer(sv.ID, version)
		select {
		case <-attempt.ctx.Done():
			return
		default:
		}
		var w *session.World
		if err == nil {
			w, err = l.DialWorldContext(attempt.ctx, ip, port)
		}
		attempt.deliver(func() {
			a.sess = nil // SelectServer closed the login socket.
			a.servers.Busy = false
			if err != nil {
				clientlog.Warnf("World connection failed: %v", err)
				a.backToLogin("")
				a.showLoginError(a.worldMessage(err))
				return
			}
			a.playUISound("ui_login001.ogg") // native 0x4eb3c7: connected to the game server
			a.world, a.state = w, game.New()
			a.characterSlotFile = characterSlotPath(a.cfg, sv.ID, l.Result.UserUID)
			a.restoreCharacterSlot = true
			a.screen = screenCharacters
		}, func() {
			if w != nil {
				w.Close()
			}
		})
	}()
}

// ---- saved ID (LOGIN_ID_SAVE / LOGIN ID of the original) ----

func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "shaiya-go", "login.txt")
}

func (a *App) loadSavedID() {
	b, err := os.ReadFile(configPath())
	if err != nil {
		return
	}
	if id := strings.TrimSpace(string(b)); id != "" {
		a.login.ID.Text, a.login.SaveID.Checked, a.login.Focus = id, true, 1
	}
}

func (a *App) saveID() {
	p := configPath()
	if p == "" {
		return
	}
	if !a.login.SaveID.Checked {
		os.Remove(p)
		return
	}
	os.MkdirAll(filepath.Dir(p), 0o700)
	os.WriteFile(p, []byte(a.login.ID.Text), 0o600)
}

// worldUIHidden reports the F11 state; the death dialog stays visible.
func (a *App) worldUIHidden() bool {
	return a.uiHidden && a.screen == screenWorld && a.state != nil && !a.state.Self.Dead
}

// uiScale is ui.UIScale: windows smaller than 1024x768 draw the UI shrunk.
func (a *App) uiScale(w, h int) float64 { return float64(ui.UIScale(w, h)) }
