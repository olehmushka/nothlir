package kinship_test

import (
	"context"
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/kinship"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// newRandom gives the same numbers in each run.
func newRandom() *rand.Rand { return rand.New(rand.NewPCG(3, 9)) }

// answers are the other contexts.
type answers struct {
	family      kinship.Family
	mayRead     bool
	accessError error
	// limits collects the limits that Genealogy was asked with. It can be nil.
	limits *[]int
}

func (a answers) MayRead(context.Context, shared.ID, shared.ID) (bool, error) {
	return a.mayRead, a.accessError
}

func (a answers) Around(_ context.Context, _, _, _ shared.ID, limit int) (kinship.Family, error) {
	if a.limits != nil {
		*a.limits = append(*a.limits, limit)
	}
	return a.family, nil
}

// MAP-003
func TestMAP003AccessIsCheckedFirst(t *testing.T) {
	failure := errors.New("failure")
	for _, tt := range []struct {
		name   string
		access answers
		want   error
		asked  int
	}{
		{"stranger", answers{}, kinship.ErrNotFound, 0},
		{"no answer", answers{mayRead: true, accessError: failure}, failure, 0},
		{"member", answers{mayRead: true}, nil, 1},
	} {
		for question, ask := range map[string]func(*kinship.Service) error{
			"tree view": func(service *kinship.Service) error {
				_, err := service.TreeView(t.Context(), shared.NewID(), shared.NewID(), shared.NewID())
				return err
			},
			"relatives": func(service *kinship.Service) error {
				_, err := service.Relatives(t.Context(), shared.NewID(), shared.NewID(), shared.NewID())
				return err
			},
		} {
			var limits []int
			if err := ask(kinship.NewService(answers{limits: &limits}, tt.access)); !errors.Is(err, tt.want) {
				t.Errorf("%s, %s: %v, want %v", question, tt.name, err, tt.want)
			}
			if len(limits) != tt.asked || tt.asked == 1 && limits[0] != 3 {
				t.Errorf("%s, %s: Genealogy was asked with the limits %v, want %d questions with 3", question, tt.name, limits, tt.asked)
			}
		}
	}
}
