package genealogy_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// name returns the values of a name with one English form.
func name(nameType, fullName string) genealogy.NewNameValues {
	return genealogy.NewNameValues{Type: nameType, Forms: []genealogy.NewForm{{Language: "en", FullName: fullName, Original: true}}}
}

// GEN-015
func TestGEN015MainNameWithoutAChoice(t *testing.T) {
	tests := []struct {
		name  string
		names []genealogy.NewNameValues
		want  string
	}{
		{"the birth name", []genealogy.NewNameValues{name("married", "Olena Bondar"), name("birth", "Olena Koval")}, "Olena Koval"},
		{"the first birth name", []genealogy.NewNameValues{name("birth", "Olena Koval"), name("birth", "Olha Koval")}, "Olena Koval"},
		{"the first name", []genealogy.NewNameValues{name("religious", "Helena"), name("married", "Olena Bondar")}, "Helena"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			person, err := genealogy.NewPerson(shared.NewID(), genealogy.NewPersonValues{Names: tt.names})
			if err != nil {
				t.Fatal(err)
			}
			if got, ok := person.MainName(); !ok || got.In("en").FullName != tt.want {
				t.Errorf("main name = %+v, %v, want %s", got, ok, tt.want)
			}
		})
	}
}

// GEN-040
func TestGEN040PersonWithoutAName(t *testing.T) {
	person, err := genealogy.NewPerson(shared.NewID(), genealogy.NewPersonValues{})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := person.MainName(); ok {
		t.Errorf("main name = %+v, want none", got)
	}
}

// GEN-019
func TestGEN019SexIsAnOpenClaimOrLeftOut(t *testing.T) {
	for _, value := range []string{"male", "female", "other"} {
		person, err := genealogy.NewPerson(shared.NewID(), genealogy.NewPersonValues{Sex: &value})
		if err != nil {
			t.Fatal(err)
		}
		sex := person.Sex
		if sex == nil || sex.ID == (shared.ID{}) || sex.Status != genealogy.Open || sex.Version != 1 || string(sex.Value) != value {
			t.Errorf("sex = %+v, want a new open claim with %s", sex, value)
		}
	}
	// The name does not say the sex.
	person, err := genealogy.NewPerson(shared.NewID(), genealogy.NewPersonValues{Names: []genealogy.NewNameValues{name("birth", "Olena Koval")}})
	if err != nil || person.Sex != nil {
		t.Errorf("sex = %+v, %v, want none", person.Sex, err)
	}
	for _, value := range []string{"", "unknown", "Male"} {
		if _, err := genealogy.NewPerson(shared.NewID(), genealogy.NewPersonValues{Sex: &value}); !errors.Is(err, genealogy.ErrSexMalformed) {
			t.Errorf("%q: error = %v, want %v", value, err, genealogy.ErrSexMalformed)
		}
	}
}

// ports are all ports of the service. They remember which ones were used.
type ports struct {
	mayRead, mayChange bool
	accessError        error
	used               []string
}

func (p *ports) MayRead(context.Context, shared.ID, shared.ID) (bool, error) {
	return p.mayRead, p.accessError
}

func (p *ports) MayChange(context.Context, shared.ID, shared.ID) (bool, error) {
	return p.mayChange, p.accessError
}

func (p *ports) Add(context.Context, genealogy.Person) error {
	p.used = append(p.used, "add")
	return nil
}

func (p *ports) Person(context.Context, shared.ID, shared.ID) (genealogy.Person, error) {
	p.used = append(p.used, "person")
	return genealogy.Person{}, nil
}

func (p *ports) People(context.Context, shared.ID, []shared.ID) ([]genealogy.Person, error) {
	p.used = append(p.used, "people")
	return nil, nil
}

func (p *ports) LinksOf(context.Context, shared.ID, []shared.ID) ([]genealogy.Parentage, []genealogy.Union, error) {
	p.used = append(p.used, "links of")
	return nil, nil, nil
}

func (p *ports) PersonForChange(context.Context, shared.ID, shared.ID) (genealogy.Person, error) {
	p.used = append(p.used, "person for change")
	return genealogy.Person{}, nil
}

func (p *ports) StartWith(context.Context, shared.ID, shared.ID) error {
	p.used = append(p.used, "start with")
	return nil
}

func (p *ports) FirstPerson(context.Context, shared.ID) (*genealogy.FirstPerson, error) {
	p.used = append(p.used, "first person")
	return nil, nil
}

func (p *ports) FirstPersonForChange(context.Context, shared.ID) (*genealogy.FirstPerson, error) {
	p.used = append(p.used, "first person for change")
	return nil, nil
}

func (p *ports) SaveFirstPerson(context.Context, shared.ID, genealogy.FirstPerson) error {
	p.used = append(p.used, "save first person")
	return nil
}

func (p *ports) AddedFirst(context.Context, shared.ID) (shared.ID, error) {
	p.used = append(p.used, "added first")
	return shared.ID{}, nil
}

func (p *ports) ForgetFirstPerson(context.Context, shared.ID) error {
	p.used = append(p.used, "forget first person")
	return nil
}

func (p *ports) PersonForDeletion(context.Context, shared.ID, shared.ID) (genealogy.Person, error) {
	p.used = append(p.used, "person for deletion")
	return genealogy.Person{}, nil
}

func (p *ports) DeletePerson(context.Context, shared.ID, shared.ID) error {
	p.used = append(p.used, "delete person")
	return nil
}

func (p *ports) RestorePerson(context.Context, shared.ID, shared.ID) (time.Time, error) {
	p.used = append(p.used, "restore person")
	return time.Time{}, nil
}

func (p *ports) DeletedPart(context.Context, shared.ID, *genealogy.DeletedPlace, int) ([]genealogy.DeletedEntry, error) {
	p.used = append(p.used, "deleted part")
	return nil, nil
}

func (p *ports) AddName(context.Context, shared.ID, shared.ID, genealogy.Name) error {
	p.used = append(p.used, "add name")
	return nil
}

func (p *ports) SaveName(context.Context, shared.ID, genealogy.Name) error {
	p.used = append(p.used, "save name")
	return nil
}

func (p *ports) DeleteName(context.Context, shared.ID, shared.ID) error {
	p.used = append(p.used, "delete name")
	return nil
}

func (p *ports) SaveMainName(context.Context, genealogy.Person) error {
	p.used = append(p.used, "save main name")
	return nil
}

func (p *ports) SaveSex(context.Context, genealogy.Person) error {
	p.used = append(p.used, "save sex")
	return nil
}

func (p *ports) LockLinks(context.Context, shared.ID) error {
	p.used = append(p.used, "lock links")
	return nil
}

func (p *ports) Parents(context.Context, shared.ID, shared.ID) ([]genealogy.Parent, error) {
	p.used = append(p.used, "parents")
	return nil, nil
}

func (p *ports) IsAncestor(context.Context, shared.ID, shared.ID, shared.ID, []shared.ID) (bool, error) {
	p.used = append(p.used, "is ancestor")
	return false, nil
}

func (p *ports) AddParentage(context.Context, shared.ID, genealogy.Parentage) error {
	p.used = append(p.used, "add parentage")
	return nil
}

func (p *ports) OtherBirthParents(context.Context, shared.ID, shared.ID) ([]genealogy.Parent, error) {
	p.used = append(p.used, "other birth parents")
	return nil, nil
}

func (p *ports) SaveParentage(context.Context, shared.ID, genealogy.Parentage) error {
	p.used = append(p.used, "save parentage")
	return nil
}

func (p *ports) DeleteParentage(context.Context, shared.ID, shared.ID) error {
	p.used = append(p.used, "delete parentage")
	return nil
}

func (p *ports) Union(context.Context, shared.ID, shared.ID) (genealogy.Union, error) {
	p.used = append(p.used, "union")
	return genealogy.Union{}, nil
}

func (p *ports) IsUnionDeleted(context.Context, shared.ID, genealogy.Partners) (bool, error) {
	p.used = append(p.used, "is union deleted")
	return false, nil
}

func (p *ports) UnionOf(context.Context, shared.ID, genealogy.Partners) (genealogy.Union, error) {
	p.used = append(p.used, "union of")
	return genealogy.Union{}, nil
}

func (p *ports) AddUnion(context.Context, shared.ID, genealogy.Union) error {
	p.used = append(p.used, "add union")
	return nil
}

func (p *ports) SaveUnionKind(context.Context, shared.ID, genealogy.Union) error {
	p.used = append(p.used, "save union kind")
	return nil
}

func (p *ports) DeleteUnion(context.Context, shared.ID, genealogy.Union) error {
	p.used = append(p.used, "delete union")
	return nil
}

func (p *ports) PrepareList(context.Context, shared.ID, genealogy.Language) error {
	p.used = append(p.used, "prepare list")
	return nil
}

func (p *ports) SaveInList(context.Context, genealogy.Person) error {
	p.used = append(p.used, "save in list")
	return nil
}

func (p *ports) ListPart(context.Context, shared.ID, string, *genealogy.Place, int) ([]genealogy.ListEntry, error) {
	p.used = append(p.used, "list part")
	return nil, nil
}

func (p *ports) Languages(ctx context.Context, user, tree shared.ID) (genealogy.Languages, error) {
	if ok, err := p.MayRead(ctx, user, tree); err != nil || !ok {
		return genealogy.Languages{}, errors.Join(err, genealogy.ErrNotFound)
	}
	return genealogy.Languages{}, nil
}

func (p *ports) Record(context.Context, genealogy.Change) error {
	p.used = append(p.used, "record")
	return nil
}

func (p *ports) InTransaction(ctx context.Context, work func(context.Context) error) error {
	return work(ctx)
}

// MAP-003
func TestMAP003AccessIsCheckedFirst(t *testing.T) {
	failure, wrong := errors.New("failure"), "wrong"
	tests := []struct {
		name               string
		mayRead, mayChange bool
		accessError        error
		wantAdd, wantGet   error
		used               []string
	}{
		{"stranger", false, false, nil, genealogy.ErrNotFound, genealogy.ErrNotFound, nil},
		{"reader", true, false, nil, genealogy.ErrNotFound, nil, []string{"person", "prepare list", "list part", "first person"}},
		{"no answer", true, true, failure, failure, failure, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &ports{mayRead: tt.mayRead, mayChange: tt.mayChange, accessError: tt.accessError}
			service := genealogy.NewService(p, p, p, p)
			// The values are wrong too, but only a member may learn that.
			if _, err := service.Add(t.Context(), shared.NewID(), shared.NewID(), genealogy.NewPersonValues{Sex: &wrong}); !errors.Is(err, tt.wantAdd) {
				t.Errorf("add = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.AddName(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), genealogy.NewNameValues{}); !errors.Is(err, tt.wantAdd) {
				t.Errorf("add a name = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.ChangeName(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID(), 1, genealogy.NewNameValues{}); !errors.Is(err, tt.wantAdd) {
				t.Errorf("change a name = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.ChangeSex(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), nil, &wrong); !errors.Is(err, tt.wantAdd) {
				t.Errorf("change the sex = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.ChooseMainName(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), 1, shared.NewID()); !errors.Is(err, tt.wantAdd) {
				t.Errorf("choose the main name = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.DeleteName(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID(), 1); !errors.Is(err, tt.wantAdd) {
				t.Errorf("delete a name = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.AddParentage(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), genealogy.NewParentageValues{Kind: wrong}); !errors.Is(err, tt.wantAdd) {
				t.Errorf("add a parentage = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.ChangeParentage(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID(), 1, wrong); !errors.Is(err, tt.wantAdd) {
				t.Errorf("change a parentage = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.DeleteParentage(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID(), 1); !errors.Is(err, tt.wantAdd) {
				t.Errorf("delete a parentage = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.AddUnion(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), genealogy.NewUnionValues{Kind: &wrong}); !errors.Is(err, tt.wantAdd) {
				t.Errorf("add a union = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.AddRelative(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), genealogy.NewRelativeValues{Relation: wrong}); !errors.Is(err, tt.wantAdd) {
				t.Errorf("add a relative = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.ChangeUnionKind(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), nil, &wrong); !errors.Is(err, tt.wantAdd) {
				t.Errorf("change the kind of a union = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.DeleteUnion(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), nil); !errors.Is(err, tt.wantAdd) {
				t.Errorf("delete a union = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.Delete(t.Context(), shared.NewID(), shared.NewID(), shared.NewID(), []shared.ID{shared.NewID()}); !errors.Is(err, tt.wantAdd) {
				t.Errorf("delete a person = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.Get(t.Context(), shared.NewID(), shared.NewID(), shared.NewID()); !errors.Is(err, tt.wantGet) {
				t.Errorf("get = %v, want %v", err, tt.wantGet)
			}
			if _, err := service.List(t.Context(), shared.NewID(), shared.NewID(), "", nil); !errors.Is(err, tt.wantGet) {
				t.Errorf("list = %v, want %v", err, tt.wantGet)
			}
			if _, err := service.ChooseFirstPerson(t.Context(), shared.NewID(), shared.NewID(), 1, shared.NewID()); !errors.Is(err, tt.wantAdd) {
				t.Errorf("choose the first person = %v, want %v", err, tt.wantAdd)
			}
			if _, err := service.FirstPerson(t.Context(), shared.NewID(), shared.NewID()); !errors.Is(err, tt.wantGet) {
				t.Errorf("first person = %v, want %v", err, tt.wantGet)
			}
			if !reflect.DeepEqual(p.used, tt.used) {
				t.Errorf("used = %v, want %v", p.used, tt.used)
			}
		})
	}
}
