package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gocql/gocql"
	"github.com/VanshDevChoudhary/synapse/internal/auth"
	"github.com/VanshDevChoudhary/synapse/internal/config"
	"github.com/VanshDevChoudhary/synapse/internal/crdt"
	"github.com/VanshDevChoudhary/synapse/internal/ot"
	"github.com/VanshDevChoudhary/synapse/internal/store"
)

type seedCtx struct {
	users    *store.UserStore
	channels *store.ChannelStore
	messages *store.MessageStore
	docs     *store.DocumentStore
	session  *gocql.Session
}

func main() {
	cfg := config.Load()

	fmt.Printf("seed: connecting to %s keyspace=%s\n", cfg.ScyllaHosts, cfg.ScyllaKeyspace)

	session, err := store.NewSession(cfg.ScyllaHosts, cfg.ScyllaKeyspace)
	if err != nil {
		log.Fatalf("seed: scylla connect failed: %v", err)
	}
	defer session.Close()

	s := &seedCtx{
		users:    store.NewUserStore(session),
		channels: store.NewChannelStore(session),
		messages: store.NewMessageStore(session),
		docs:     store.NewDocumentStore(session),
		session:  session,
	}

	ctx := context.Background()

	alice, bob, charlie, dana := s.seedUsers(ctx)
	engCh, desCh, generalCh := s.seedChannels(ctx, alice, bob, charlie, dana)
	s.seedMessages(ctx, engCh, desCh, generalCh, alice, bob, charlie, dana)
	s.seedDocument(ctx, engCh, alice, bob)
	s.seedDesignDoc(ctx, desCh, bob, charlie)

	fmt.Println("\n--- Seed Summary ---")
	fmt.Printf("Users:    alice (%s), bob (%s), charlie (%s), dana (%s)\n", alice.id, bob.id, charlie.id, dana.id)
	fmt.Printf("Channels: engineering (%s), design (%s), general (%s)\n", engCh, desCh, generalCh)
	fmt.Println("Messages: 25 in #engineering, 18 in #design, 12 in #general")
	fmt.Println("Documents: 'Architecture Notes' (6 blocks), 'Design System' (5 blocks)")
	fmt.Println("Conflicts: 1 unresolved, 1 resolved")
	fmt.Println("\nLogin:")
	fmt.Println("  alice@demo.com   / password123")
	fmt.Println("  bob@demo.com     / password123")
	fmt.Println("  charlie@demo.com / password123")
	fmt.Println("  dana@demo.com    / password123")
	fmt.Println("seed: done")
	os.Exit(0)
}

type demoUser struct {
	id       string
	username string
}

func (s *seedCtx) seedUsers(ctx context.Context) (alice, bob, charlie, dana demoUser) {
	fmt.Println("seed: creating users...")

	type userDef struct {
		email    string
		username string
		password string
	}

	defs := []userDef{
		{"alice@demo.com", "alice", "password123"},
		{"bob@demo.com", "bob", "password123"},
		{"charlie@demo.com", "charlie", "password123"},
		{"dana@demo.com", "dana", "password123"},
	}

	var users []demoUser
	for _, d := range defs {
		hash, err := auth.HashPassword(d.password)
		if err != nil {
			log.Fatalf("seed: hash failed for %s: %v", d.username, err)
		}

		uid, _ := gocql.RandomUUID()
		now := time.Now()

		if err := s.session.Query(
			"INSERT INTO users (id, email, username, password_hash, avatar_url, created_at) VALUES (?, ?, ?, ?, ?, ?)",
			uid, d.email, d.username, hash, "", now,
		).WithContext(ctx).Exec(); err != nil {
			log.Fatalf("seed: create user %s: %v", d.username, err)
		}

		if err := s.session.Query(
			"INSERT INTO users_by_email (email, user_id) VALUES (?, ?)",
			d.email, uid,
		).WithContext(ctx).Exec(); err != nil {
			log.Fatalf("seed: create user_by_email %s: %v", d.username, err)
		}

		users = append(users, demoUser{id: uid.String(), username: d.username})
		fmt.Printf("  + %s (%s)\n", d.username, uid)
	}

	return users[0], users[1], users[2], users[3]
}

func (s *seedCtx) seedChannels(ctx context.Context, alice, bob, charlie, dana demoUser) (engID, desID, generalID string) {
	fmt.Println("seed: creating channels...")

	eng, err := s.channels.CreateChannel(ctx, "engineering", "Backend architecture, infra, and sprint planning", alice.id)
	if err != nil {
		log.Fatalf("seed: create engineering channel: %v", err)
	}
	des, err := s.channels.CreateChannel(ctx, "design", "UI/UX discussions and component library", bob.id)
	if err != nil {
		log.Fatalf("seed: create design channel: %v", err)
	}
	gen, err := s.channels.CreateChannel(ctx, "general", "Watercooler, announcements, random", charlie.id)
	if err != nil {
		log.Fatalf("seed: create general channel: %v", err)
	}

	allUsers := []demoUser{alice, bob, charlie, dana}

	// engineering — alice owns
	s.mustAddMember(ctx, eng.ID, alice, "owner")
	s.mustAddMember(ctx, eng.ID, bob, "member")
	s.mustAddMember(ctx, eng.ID, charlie, "member")
	s.mustAddMember(ctx, eng.ID, dana, "member")

	// design — bob owns
	s.mustAddMember(ctx, des.ID, bob, "owner")
	s.mustAddMember(ctx, des.ID, alice, "member")
	s.mustAddMember(ctx, des.ID, charlie, "member")
	s.mustAddMember(ctx, des.ID, dana, "member")

	// general — all members
	for i, u := range allUsers {
		role := "member"
		if i == 2 {
			role = "owner"
		}
		s.mustAddMember(ctx, gen.ID, u, role)
	}

	fmt.Printf("  + engineering (%s)\n", eng.ID)
	fmt.Printf("  + design (%s)\n", des.ID)
	fmt.Printf("  + general (%s)\n", gen.ID)

	return eng.ID, des.ID, gen.ID
}

func (s *seedCtx) mustAddMember(ctx context.Context, channelID string, u demoUser, role string) {
	if err := s.channels.AddMember(ctx, channelID, u.id, u.username, role); err != nil {
		log.Fatalf("seed: add member %s to %s: %v", u.username, channelID, err)
	}
}

var engConversation = []struct {
	user int // 0=alice, 1=bob, 2=charlie, 3=dana
	text string
}{
	{0, "hey, did you see the latency numbers from yesterday's load test?"},
	{1, "yeah 120ms p99 on the write path. not great"},
	{0, "the bottleneck is the dual-write to scylla. we do channel_members + channels_by_user synchronously"},
	{1, "could we batch those into a single round trip?"},
	{0, "scylla doesn't support multi-table batches across partition keys"},
	{1, "right, different partitions. what about making channels_by_user async?"},
	{0, "that's what i was thinking. fire-and-forget with a retry queue"},
	{1, "redis stream for the retry?"},
	{0, "nah just an in-memory buffer with exponential backoff. we don't need durability for a denorm table"},
	{1, "fair. worst case the user's channel list is stale for a few seconds"},
	{0, "exactly. the source of truth is still channel_members"},
	{1, "ok i'll spike that tomorrow. separate topic — the OT conflict resolution UI"},
	{0, "what about it?"},
	{1, "the diff view looks weird when both users edited the same paragraph. the highlights overlap"},
	{0, "are you using the block-level diff or character-level?"},
	{1, "block level. showing version_a and version_b side by side"},
	{0, "try splitting it into a proper two-column layout. left=yours, right=theirs"},
	{1, "yeah that would work. i'll need to pull both versions from the conflict marker"},
	{0, "the versions are stored as stringified JSON in version_a/version_b. you can parse those back into block content"},
	{1, "got it. also the resolve button should probably require a confirmation"},
	{0, "agree. once you resolve there's no undo"},
	{1, "i'll add a modal with a preview of the merged result"},
	{0, "nice. anything else blocking you?"},
	{1, "nope, should be good. gonna grab lunch then work on the diff view"},
	{0, "cool. ping me if the version parsing gives you trouble"},
}

var designConversation = []struct {
	user int
	text string
}{
	{1, "pushed the new color tokens to the design system doc. espresso palette is locked in"},
	{2, "nice. the contrast ratio on espresso-500 over 900 might be tight for body text"},
	{1, "checked it — 4.7:1 which passes AA. we use espresso-200 for body anyway"},
	{2, "fair enough. what about the amber accent? any a11y concerns?"},
	{1, "amber on espresso-900 is 5.2:1, clean pass. amber on espresso-800 drops to 4.1 though"},
	{2, "so we keep amber buttons on dark bg only. got it"},
	{3, "are we using Inter everywhere or mixing fonts?"},
	{1, "Inter for UI, Playfair Display for hero headings only. the serif adds weight to landing pages"},
	{3, "love the combo. what about code blocks?"},
	{1, "monospace stack: 'SF Mono', 'Fira Code', monospace. green-on-dark terminal aesthetic"},
	{2, "the skeleton loaders alice built look great btw. subtle pulse animation"},
	{0, "thanks! tried to keep them close to the actual content layout so the jump feels minimal"},
	{3, "one thing — the channel sidebar active state. white bg on dark feels jarring"},
	{1, "hmm you're right. maybe a softer highlight? espresso-200 with lower opacity?"},
	{0, "or just use a left border accent in amber instead of the full bg"},
	{2, "left border is cleaner. let me mock that up"},
	{3, "also the presence dots need to be bigger. 2.5px is hard to see at 1080p"},
	{1, "bump to 8px with the border trick? 6px dot + 2px border-espresso-800"},
}

var generalConversation = []struct {
	user int
	text string
}{
	{2, "anyone else's docker eating 30gb of disk space?"},
	{0, "lol yes. docker system prune is your friend"},
	{1, "i just set up a cron job to prune weekly. saved my sanity"},
	{3, "speaking of — are we doing friday demos this week?"},
	{0, "yeah 3pm IST. i'll show the P2P transport switching"},
	{1, "i can demo the conflict resolution flow"},
	{2, "i'll have the skeleton loaders PR up by then too"},
	{3, "perfect. should we record it?"},
	{0, "good idea. we can use it for the README showcase"},
	{2, "i'll set up OBS. anyone have a good screen recording setup on linux?"},
	{1, "SimpleScreenRecorder works. just make sure to capture the right monitor"},
	{3, "meeting notes doc is in #engineering if anyone needs to add agenda items"},
}

func (s *seedCtx) seedMessages(ctx context.Context, engCh, desCh, generalCh string, alice, bob, charlie, dana demoUser) {
	users := []demoUser{alice, bob, charlie, dana}

	fmt.Println("seed: inserting messages in #engineering...")
	for _, msg := range engConversation {
		u := users[msg.user]
		time.Sleep(2 * time.Millisecond)
		_, err := s.messages.InsertMessage(ctx, engCh, u.id, u.username, msg.text)
		if err != nil {
			log.Fatalf("seed: insert message: %v", err)
		}
	}
	fmt.Printf("  + %d messages in #engineering\n", len(engConversation))

	fmt.Println("seed: inserting messages in #design...")
	for _, msg := range designConversation {
		u := users[msg.user]
		time.Sleep(2 * time.Millisecond)
		_, err := s.messages.InsertMessage(ctx, desCh, u.id, u.username, msg.text)
		if err != nil {
			log.Fatalf("seed: insert message: %v", err)
		}
	}
	fmt.Printf("  + %d messages in #design\n", len(designConversation))

	fmt.Println("seed: inserting messages in #general...")
	for _, msg := range generalConversation {
		u := users[msg.user]
		time.Sleep(2 * time.Millisecond)
		_, err := s.messages.InsertMessage(ctx, generalCh, u.id, u.username, msg.text)
		if err != nil {
			log.Fatalf("seed: insert message: %v", err)
		}
	}
	fmt.Printf("  + %d messages in #general\n", len(generalConversation))
}

func (s *seedCtx) seedDocument(ctx context.Context, channelID string, alice, bob demoUser) {
	fmt.Println("seed: creating document 'Architecture Notes'...")

	doc, err := s.docs.CreateDocument(ctx, "Architecture Notes", channelID, alice.id)
	if err != nil {
		log.Fatalf("seed: create document: %v", err)
	}

	type blockDef struct {
		btype   string
		content string
		author  demoUser
	}

	blocks := []blockDef{
		{"heading", "Synapse Architecture Overview", alice},
		{"paragraph", "The backend is split into three layers: API handlers, domain logic (OT + CRDT engines), and persistence. Each layer communicates through well-defined interfaces so we can swap implementations without touching the rest.", alice},
		{"paragraph", "ScyllaDB handles all durable storage. Tables are denormalized by access pattern — we accept the write amplification in exchange for single-partition reads. Redis is used only for ephemeral data: presence cache and pub/sub routing between API nodes.", bob},
		{"code", "// Message ordering uses TimeUUID (type 1 UUID)\n// This gives us globally unique, time-sortable IDs\n// without coordination between nodes\nmsgID := gocql.TimeUUID()\nsession.Query(\n  `INSERT INTO messages (...) VALUES (?, ?, ?, ?, ?, ?)`,\n  chID, msgID, userID, username, content, time.Now(),\n).Exec()", alice},
		{"list", "- OT engine handles document mutations with TP1 transformation\n- Vector clocks track causal history per operation\n- Conflicts are recorded as markers, not auto-resolved\n- Compose pass merges sequential ops from same user (offline batch)", bob},
		{"paragraph", "WebRTC kicks in when a channel crosses the P2P threshold (default 50 connected clients). Below that, everything routes through the WebSocket hub. The signaling relay handles offer/answer/ICE exchange between peers — no TURN server needed for the demo since we assume LAN or same-network deployment.", alice},
	}

	blockIDs := make([]string, len(blocks))
	vc := crdt.NewVectorClock()
	serverVersion := 0

	for i, b := range blocks {
		bid, _ := gocql.RandomUUID()
		blockIDs[i] = bid.String()

		if err := s.docs.InsertBlock(ctx, doc.ID, blockIDs[i], b.btype, b.content, i, b.author.id); err != nil {
			log.Fatalf("seed: insert block %d: %v", i, err)
		}

		vc.Increment(b.author.id)
		serverVersion++

		op := ot.Operation{
			Type:    ot.InsertBlock,
			BlockID: blockIDs[i],
			Content: ot.BlockContent{
				Type: b.btype,
				Text: b.content,
			},
			UserID:        b.author.id,
			VectorClock:   vc.Copy(),
			ServerVersion: serverVersion,
		}
		if i > 0 {
			op.AfterID = blockIDs[i-1]
		}

		if err := s.docs.AppendOperation(doc.ID, op); err != nil {
			log.Fatalf("seed: append op %d: %v", i, err)
		}
		time.Sleep(2 * time.Millisecond)
	}

	if err := s.docs.SetVersion(doc.ID, serverVersion); err != nil {
		log.Fatalf("seed: set doc version: %v", err)
	}

	fmt.Printf("  + document %s with %d blocks, version=%d\n", doc.ID, len(blocks), serverVersion)

	s.seedConflicts(ctx, doc.ID, blockIDs, alice, bob, &serverVersion, vc)
}

func (s *seedCtx) seedDesignDoc(ctx context.Context, channelID string, bob, charlie demoUser) {
	fmt.Println("seed: creating document 'Design System'...")

	doc, err := s.docs.CreateDocument(ctx, "Design System", channelID, bob.id)
	if err != nil {
		log.Fatalf("seed: create design doc: %v", err)
	}

	type blockDef struct {
		btype   string
		content string
		author  demoUser
	}

	blocks := []blockDef{
		{"heading", "Midnight Espresso Design System", bob},
		{"paragraph", "The visual language is built around the espresso color palette — warm neutrals ranging from near-black (950: #0A0908) to off-white (100: #F5F5F4). Amber (#ec9c13) serves as the primary accent for interactive elements, CTAs, and focus states.", bob},
		{"code", "colors: {\n  espresso: {\n    950: '#0A0908',\n    900: '#12100E',\n    800: '#1C1917',\n    700: '#2E2A27',\n    600: '#44403C',\n    500: '#78716C',\n  },\n  amber: {\n    DEFAULT: '#ec9c13',\n    hover: '#d48b0f',\n    glow: 'rgba(236, 156, 19, 0.15)',\n  },\n}", charlie},
		{"list", "- Typography: Inter (UI) + Playfair Display (headings)\n- Spacing: 4px base grid, 8px component padding\n- Borders: 1px espresso-700 default, amber on focus\n- Animations: 150ms ease for hovers, 300ms for transitions\n- Shadows: minimal, used only on elevated cards and dropdowns", bob},
		{"paragraph", "Component states follow a consistent pattern: default uses espresso-500 text, hover transitions to espresso-200 or amber depending on emphasis level, active states use scale(0.98) for tactile feedback. Disabled elements drop to 40% opacity with cursor-not-allowed.", charlie},
	}

	vc := crdt.NewVectorClock()
	serverVersion := 0

	for i, b := range blocks {
		bid, _ := gocql.RandomUUID()

		if err := s.docs.InsertBlock(ctx, doc.ID, bid.String(), b.btype, b.content, i, b.author.id); err != nil {
			log.Fatalf("seed: insert design block %d: %v", i, err)
		}

		vc.Increment(b.author.id)
		serverVersion++

		op := ot.Operation{
			Type:    ot.InsertBlock,
			BlockID: bid.String(),
			Content: ot.BlockContent{Type: b.btype, Text: b.content},
			UserID:        b.author.id,
			VectorClock:   vc.Copy(),
			ServerVersion: serverVersion,
		}

		if err := s.docs.AppendOperation(doc.ID, op); err != nil {
			log.Fatalf("seed: append design op %d: %v", i, err)
		}
		time.Sleep(2 * time.Millisecond)
	}

	if err := s.docs.SetVersion(doc.ID, serverVersion); err != nil {
		log.Fatalf("seed: set design doc version: %v", err)
	}

	fmt.Printf("  + document %s with %d blocks\n", doc.ID, len(blocks))
}

func (s *seedCtx) seedConflicts(ctx context.Context, docID string, blockIDs []string, alice, bob demoUser, serverVersion *int, vc crdt.VectorClock) {
	fmt.Println("seed: creating conflict scenarios...")

	// Conflict 1: UNRESOLVED — both edited paragraph at index 2
	conflictBlockID := blockIDs[2]
	aliceVersion := `{"type":"paragraph","text":"ScyllaDB handles all durable storage. Tables are denormalized by access pattern — we accept the write amplification for single-partition reads. Redis is ephemeral only: presence + pub/sub. We should consider adding a write-behind cache layer for hot partitions."}`
	bobVersion := `{"type":"paragraph","text":"ScyllaDB handles durable storage with denormalized tables optimized per query. Write amplification is the tradeoff. Redis covers presence and cross-node pub/sub. The current Redis setup might need sentinel for HA in production."}`

	cm1, err := s.docs.CreateConflictMarker(ctx, docID, conflictBlockID, aliceVersion, bobVersion, alice.id, bob.id)
	if err != nil {
		log.Fatalf("seed: create unresolved conflict: %v", err)
	}
	fmt.Printf("  + unresolved conflict %s on block %s\n", cm1.ConflictID, conflictBlockID)

	*serverVersion++
	vc.Increment(alice.id)
	opA := ot.Operation{
		Type:    ot.UpdateBlock,
		BlockID: conflictBlockID,
		Content: ot.BlockContent{
			Type: "paragraph",
			Text: "ScyllaDB handles all durable storage. Tables are denormalized by access pattern — we accept the write amplification for single-partition reads. Redis is ephemeral only: presence + pub/sub. We should consider adding a write-behind cache layer for hot partitions.",
		},
		UserID:        alice.id,
		VectorClock:   vc.Copy(),
		ServerVersion: *serverVersion,
	}
	s.docs.AppendOperation(docID, opA)
	time.Sleep(2 * time.Millisecond)

	*serverVersion++
	vc.Increment(bob.id)
	opB := ot.Operation{
		Type:    ot.UpdateBlock,
		BlockID: conflictBlockID,
		Content: ot.BlockContent{
			Type: "paragraph",
			Text: "ScyllaDB handles durable storage with denormalized tables optimized per query. Write amplification is the tradeoff. Redis covers presence and cross-node pub/sub. The current Redis setup might need sentinel for HA in production.",
		},
		UserID:        bob.id,
		VectorClock:   vc.Copy(),
		ServerVersion: *serverVersion,
	}
	s.docs.AppendOperation(docID, opB)
	time.Sleep(2 * time.Millisecond)

	// Conflict 2: RESOLVED — both edited the list block (index 4)
	resolvedBlockID := blockIDs[4]
	aliceListVer := `{"type":"list","text":"- OT engine handles document mutations with TP1 transformation\n- Vector clocks track causal history per operation\n- Conflicts are recorded as markers, not auto-resolved\n- Compose pass merges sequential ops from same user\n- Added: fallback to last-write-wins when vector clocks are equal"}`
	bobListVer := `{"type":"list","text":"- OT engine: TP1 transformation for all op pairs\n- Vector clocks for causal ordering\n- Explicit conflict markers (no silent overwrites)\n- Offline compose optimization\n- Added: server-side validation before applying ops"}`

	cm2, err := s.docs.CreateConflictMarker(ctx, docID, resolvedBlockID, aliceListVer, bobListVer, alice.id, bob.id)
	if err != nil {
		log.Fatalf("seed: create resolved conflict: %v", err)
	}

	*serverVersion++
	vc.Increment(alice.id)
	s.docs.AppendOperation(docID, ot.Operation{
		Type:    ot.UpdateBlock,
		BlockID: resolvedBlockID,
		Content: ot.BlockContent{Type: "list", Text: jsonText(aliceListVer)},
		UserID:        alice.id,
		VectorClock:   vc.Copy(),
		ServerVersion: *serverVersion,
	})
	time.Sleep(2 * time.Millisecond)

	*serverVersion++
	vc.Increment(bob.id)
	s.docs.AppendOperation(docID, ot.Operation{
		Type:    ot.UpdateBlock,
		BlockID: resolvedBlockID,
		Content: ot.BlockContent{Type: "list", Text: jsonText(bobListVer)},
		UserID:        bob.id,
		VectorClock:   vc.Copy(),
		ServerVersion: *serverVersion,
	})

	resolution := "Accepted bob's version. Added server-side validation point to the list."
	if err := s.docs.ResolveConflictMarker(ctx, docID, cm2.ConflictID, alice.id, resolution); err != nil {
		log.Fatalf("seed: resolve conflict: %v", err)
	}

	resolvedContent := "- OT engine: TP1 transformation for all op pairs\n- Vector clocks for causal ordering\n- Explicit conflict markers (no silent overwrites)\n- Offline compose optimization\n- Server-side validation before applying ops"
	if err := s.docs.UpdateBlock(ctx, docID, resolvedBlockID, "list", resolvedContent, alice.id); err != nil {
		log.Fatalf("seed: update resolved block: %v", err)
	}

	if err := s.docs.SetVersion(docID, *serverVersion); err != nil {
		log.Fatalf("seed: set final doc version: %v", err)
	}

	fmt.Printf("  + resolved conflict %s on block %s (alice accepted bob's version)\n", cm2.ConflictID, resolvedBlockID)
}

func jsonText(raw string) string {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return raw
	}
	if t, ok := m["text"].(string); ok {
		return t
	}
	return raw
}
