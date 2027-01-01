package genealogy

import (
	"errors"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// ErrSexMalformed means a value that is not male, female or other. An unknown sex is left out instead (GEN-019).
var ErrSexMalformed = errors.New("the sex is not male, female or other")

// SexValue is what a claim about the sex says.
type SexValue string

// The values of the sex.
const (
	Male     SexValue = "male"
	Female   SexValue = "female"
	OtherSex SexValue = "other"
)

// Sex is a claim about the sex of a person.
type Sex struct {
	ID     shared.ID
	Status Status
	// Version grows with each change (MAP-009).
	Version int64
	Value   SexValue
}

// SeenSex is the claim that the user saw before a change. The version alone is not enough, because a sex that was cleared
// and set again is a new claim, and its version starts again.
type SeenSex struct {
	ID      shared.ID
	Version int64
}

func newSex(value string) (*Sex, error) {
	sex := Sex{ID: shared.NewID(), Status: Open, Version: 1, Value: SexValue(value)}
	switch sex.Value {
	case Male, Female, OtherSex:
		return &sex, nil
	}
	return nil, ErrSexMalformed
}

// is says if the user saw this sex. Both are nil when the sex is unknown.
func (s *Sex) is(seen *SeenSex) bool {
	if s == nil || seen == nil {
		return s == nil && seen == nil
	}
	return *seen == SeenSex{ID: s.ID, Version: s.Version}
}

// change returns the sex with another value and the next version. Without a value, it returns nil. If the value is the
// same, it returns the same pointer.
func (s *Sex) change(value *string) (*Sex, error) {
	if value == nil {
		return nil, nil
	}
	changed, err := newSex(*value)
	if err != nil || s == nil {
		return changed, err
	}
	if changed.Value == s.Value {
		return s, nil
	}
	changed.ID, changed.Status, changed.Version = s.ID, s.Status, s.Version+1
	return changed, nil
}

// Person is a human who lived or lives, with everything that is claimed about them.
type Person struct {
	ID   shared.ID
	Tree shared.ID
	// Version grows with each change of the chosen name (MAP-009). Each claim has its own version.
	Version int64
	// ChosenName is the ID of the name that the user chose as the main one. It is nil without a choice (GEN-015).
	ChosenName *shared.ID
	// Names are in the order in which they were added. There can be none (GEN-040).
	Names []Name
	// Sex is nil when it was left out. It is then unknown (GEN-019).
	Sex *Sex
}

// NewPersonValues is what the user says about a new person. Everything can be left out.
type NewPersonValues struct {
	Names []NewNameValues
	Sex   *string
}

// NewNameValues is what the user says about a new name.
type NewNameValues struct {
	Type  string
	Forms []NewForm
}

// NewPerson makes a person whose claims are all open, or says why it can't.
func NewPerson(tree shared.ID, values NewPersonValues) (Person, error) {
	person := Person{ID: shared.NewID(), Tree: tree, Version: 1}
	for _, given := range values.Names {
		name, err := NewName(given.Type, given.Forms)
		if err != nil {
			return Person{}, err
		}
		person.Names = append(person.Names, name)
	}
	if values.Sex != nil {
		sex, err := newSex(*values.Sex)
		if err != nil {
			return Person{}, err
		}
		person.Sex = sex
	}
	return person, nil
}

// Name returns false when the person has no name with this ID.
func (p Person) Name(id shared.ID) (Name, bool) {
	for _, name := range p.Names {
		if name.ID == id {
			return name, true
		}
	}
	return Name{}, false
}

// chooses says if the user chose the name with this ID as the main one.
func (p Person) chooses(id shared.ID) bool {
	return p.ChosenName != nil && *p.ChosenName == id
}

// choose returns the person with another choice of the main name, or without a choice, and with the next version.
func (p Person) choose(id *shared.ID) Person {
	p.ChosenName = id
	p.Version++
	return p
}

// without returns the person without the name. If it was the chosen one, there is no choice any more (GEN-015).
func (p Person) without(id shared.ID) Person {
	// This is a new list, because the old one still belongs to the person before the change.
	var names []Name
	for _, name := range p.Names {
		if name.ID != id {
			names = append(names, name)
		}
	}
	p.Names = names
	if p.chooses(id) {
		return p.choose(nil)
	}
	return p
}

// MainName returns the name that the user chose. Without a choice, it is the birth name, or the first name that was added
// if there is no birth name (GEN-015). It returns false when the person has no name.
func (p Person) MainName() (Name, bool) {
	if p.ChosenName != nil {
		if name, ok := p.Name(*p.ChosenName); ok {
			return name, true
		}
	}
	for _, name := range p.Names {
		if name.Type == Birth {
			return name, true
		}
	}
	if len(p.Names) == 0 {
		return Name{}, false
	}
	return p.Names[0], true
}
