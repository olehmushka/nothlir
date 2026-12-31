package shared_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// MAP-002
func TestMAP002NewIDIsAUniqueUUIDv7(t *testing.T) {
	seen := map[shared.ID]bool{}
	for range 1000 {
		id := shared.NewID()
		if seen[id] {
			t.Fatalf("the ID %s came twice", id)
		}
		seen[id] = true
		parsed, err := uuid.Parse(id.String())
		if err != nil {
			t.Fatal(err)
		}
		if parsed.Version() != 7 || parsed.Variant() != uuid.RFC4122 {
			t.Fatalf("%s is not a UUIDv7", id)
		}
	}
}

func TestIDIsLowercaseTextWithHyphens(t *testing.T) {
	const text = "01890a5d-ac96-774b-bcce-b302099a8057"
	if got := shared.ID(uuid.MustParse(text)).String(); got != text {
		t.Errorf("text = %s, want %s", got, text)
	}
}
