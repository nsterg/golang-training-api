package store_test

import (
	"testing"

	"training-api/internal/store"
)

// readOnly accepts only a UserReader — it cannot accidentally call Save or Delete.
func totalUsers(r store.UserReader) int {
	return len(r.GetAll())
}

// writeOnly accepts only a UserWriter — it cannot accidentally call GetAll or GetByID.
func seedUsers(w store.UserWriter, names ...string) {
	for _, name := range names {
		w.Save(store.User{Name: name, Email: name + "@example.com"})
	}
}

// fullAccess accepts the composite interface — it needs both read and write.
func transferUser(src, dst store.UserStore, id int) bool {
	u, ok := src.GetByID(id)
	if !ok {
		return false
	}
	src.Delete(id)
	dst.Save(store.User{Name: u.Name, Email: u.Email})
	return true
}

func TestMemoryStore_ImplementsUserStore(t *testing.T) {
	// Compile-time proof: *MemoryStore must satisfy the UserStore interface.
	// If MemoryStore is missing any method, this line will not compile.
	var _ store.UserStore = store.NewMemoryStore()
}

func TestMemoryStore_ImplementsUserReader(t *testing.T) {
	// A UserStore can be used anywhere a UserReader is expected —
	// because UserReader is embedded in UserStore.
	var _ store.UserReader = store.NewMemoryStore()
}

func TestMemoryStore_ImplementsUserWriter(t *testing.T) {
	var _ store.UserWriter = store.NewMemoryStore()
}

func TestUserReader_OnlySeesReads(t *testing.T) {
	s := store.NewMemoryStore()
	seedUsers(s, "Alice", "Bob", "Carol")

	if got := totalUsers(s); got != 3 {
		t.Errorf("got %d users, want 3", got)
	}
}

func TestTransferUser_UsesFullStore(t *testing.T) {
	src := store.NewMemoryStore()
	dst := store.NewMemoryStore()

	seedUsers(src, "Alice")
	users := src.GetAll()
	if len(users) != 1 {
		t.Fatalf("expected 1 user in src, got %d", len(users))
	}

	ok := transferUser(src, dst, users[0].ID)
	if !ok {
		t.Fatal("transferUser returned false")
	}

	if totalUsers(src) != 0 {
		t.Errorf("src should be empty after transfer")
	}
	if totalUsers(dst) != 1 {
		t.Errorf("dst should have 1 user after transfer")
	}
}
