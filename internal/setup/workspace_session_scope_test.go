package setup

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/fastclaw-ai/fastclaw/internal/auth"
	"github.com/fastclaw-ai/fastclaw/internal/store"
	"github.com/fastclaw-ai/fastclaw/internal/users"
)

// File APIs must scope a web session by its SESSION KEY — the directory
// the agent actually works in (agent.workspaceScopeFor). A fork branch
// keeps the SOURCE chat's chatID but gets its own key and its own
// fork-point workspace; keying by chatID routed a fork's file panel to
// the source chat's tree, so the branch showed the wrong files (or none,
// once clients filter by session prefix). IM/api sessions keep the
// chatID scope: group chats share one workspace, and api conversations
// name their folder by the caller's conversation key.
func TestWorkspaceSessionScope(t *testing.T) {
	ctx := context.Background()
	st, err := store.NewDBStore("sqlite", "file:"+filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	// A plain web chat: chat id == session key.
	if err := st.SaveSession(ctx, "u_bob", "agt_1", "s-1-plain", &store.SessionRecord{Channel: "web", ChatID: "s-1-plain"}); err != nil {
		t.Fatal(err)
	}
	// A fork branch: fresh key, chatID inherited from the source chat.
	if err := st.SaveSession(ctx, "u_bob", "agt_1", "s-2-fork", &store.SessionRecord{Channel: "web", ChatID: "s-1-plain"}); err != nil {
		t.Fatal(err)
	}
	// An api conversation: folder named by the caller's conversation key.
	if err := st.SaveSession(ctx, "u_bob", "agt_1", "sess_api", &store.SessionRecord{Channel: "api", ChatID: "conv-9"}); err != nil {
		t.Fatal(err)
	}
	// An end-user pipeline conversation (scene-edit / image flow): web
	// channel, pipeline-chosen chatID, key that is NOT a gateway-minted
	// chat key — its artifacts live under the chatID.
	if err := st.SaveSession(ctx, "u_bob", "agt_1", "snapok:edit-image:abc", &store.SessionRecord{Channel: "web", ChatID: "edit-image-abc"}); err != nil {
		t.Fatal(err)
	}
	// Someone else's session must resolve for nobody else.
	if err := st.SaveSession(ctx, "u_alice", "agt_1", "s-3-foreign", &store.SessionRecord{Channel: "web", ChatID: "s-3-foreign"}); err != nil {
		t.Fatal(err)
	}
	s := &Server{dataStore: st}
	bob := httptest.NewRequest(http.MethodPost, "/", nil)
	bob = bob.WithContext(auth.WithIdentity(bob.Context(), auth.Identity{UserID: "u_bob", Role: users.RoleUser, AuthMethod: "session"}))

	cases := []struct{ name, key, want string }{
		{"plain web chat: key == chat id", "s-1-plain", "s-1-plain"},
		{"fork branch scopes by its own key", "s-2-fork", "s-2-fork"},
		{"api conversation keeps chatID", "sess_api", "conv-9"},
		{"end-user pipeline conversation keeps chatID", "snapok:edit-image:abc", "edit-image-abc"},
		{"another user's session resolves to nothing", "s-3-foreign", ""},
		{"unknown session resolves to nothing", "s-404", ""},
	}
	for _, c := range cases {
		if got := s.workspaceSessionScope(bob.Context(), "agt_1", c.key); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
