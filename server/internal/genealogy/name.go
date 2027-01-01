// Package genealogy keeps everything that is claimed about people, unions and events.
package genealogy

import (
	"errors"
	"regexp"
	"slices"
	"strings"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// The reasons to refuse a name.
var (
	ErrNameTypeUnknown   = errors.New("the type of the name is unknown")
	ErrNoForm            = errors.New("the name has no form")
	ErrNotOneOriginal    = errors.New("the name does not have exactly one original form")
	ErrFormEmpty         = errors.New("the form of the name has no text")
	ErrLanguageMalformed = errors.New("the code of the language is malformed")
)

// Status says what the user decided about a claim. Every claim is open for now (D0010).
type Status string

// Open is the status of a new claim (GEN-001).
const Open Status = "open"

// NameType says when or where a name is used.
type NameType string

// The types of names. The types nickname and other come later.
const (
	Birth     NameType = "birth"
	Married   NameType = "married"
	Religious NameType = "religious"
)

// Name is a claim about what a person was called.
type Name struct {
	ID     shared.ID
	Status Status
	// Version grows with each change (MAP-009).
	Version int64
	Type    NameType
	// Forms are in the order in which they were added. Exactly one is the original (ONT-040).
	Forms []Form
}

// Form is a name written in one language.
type Form struct {
	Language Language
	Script   Script
	FullName string
	Parts    Parts
	Original bool
}

// Parts are the pieces of a full name. Each one can be empty.
type Parts struct {
	GivenName, Patronymic, Surname, Prefix, Suffix string
}

// NewForm is what the user says about a form. Without a full name, it is made from the parts (GEN-040).
type NewForm struct {
	Language string
	FullName string
	Parts    Parts
	Original bool
}

// NewName makes an open claim, or says why it can't.
func NewName(nameType string, forms []NewForm) (Name, error) {
	name := Name{ID: shared.NewID(), Status: Open, Version: 1, Type: NameType(nameType)}
	switch name.Type {
	case Birth, Married, Religious:
	default:
		return Name{}, ErrNameTypeUnknown
	}
	if len(forms) == 0 {
		return Name{}, ErrNoForm
	}
	originals := 0
	for _, given := range forms {
		form, err := given.form()
		if err != nil {
			return Name{}, err
		}
		if form.Original {
			originals++
		}
		name.Forms = append(name.Forms, form)
	}
	if originals != 1 {
		return Name{}, ErrNotOneOriginal
	}
	return name, nil
}

// change returns the name with other values and the next version. If the values are the same, the name stays as it is.
func (n Name) change(values NewNameValues) (Name, error) {
	changed, err := NewName(values.Type, values.Forms)
	if err != nil {
		return Name{}, err
	}
	if changed.Type == n.Type && slices.Equal(changed.Forms, n.Forms) {
		return n, nil
	}
	changed.ID, changed.Status, changed.Version = n.ID, n.Status, n.Version+1
	return changed, nil
}

// In returns the first form that was added in the language (GEN-042), or the original if there is none (ONT-040).
func (n Name) In(language Language) Form {
	var original Form
	for _, form := range n.Forms {
		if form.Language == language {
			return form
		}
		if form.Original {
			original = form
		}
	}
	return original
}

// form checks the values and adds what the user does not enter.
func (f NewForm) form() (Form, error) {
	language, err := parseLanguage(f.Language)
	if err != nil {
		return Form{}, err
	}
	parts := f.Parts.trimmed()
	fullName := strings.TrimSpace(f.FullName)
	if fullName == "" {
		fullName = parts.fullName()
	}
	if fullName == "" {
		return Form{}, ErrFormEmpty
	}
	return Form{Language: language, Script: scriptOf(fullName), FullName: fullName, Parts: parts, Original: f.Original}, nil
}

func (p Parts) trimmed() Parts {
	return Parts{
		GivenName:  strings.TrimSpace(p.GivenName),
		Patronymic: strings.TrimSpace(p.Patronymic),
		Surname:    strings.TrimSpace(p.Surname),
		Prefix:     strings.TrimSpace(p.Prefix),
		Suffix:     strings.TrimSpace(p.Suffix),
	}
}

// fullName puts the given name before the surname in every language (GEN-040).
func (p Parts) fullName() string {
	var words []string
	for _, part := range []string{p.Prefix, p.GivenName, p.Patronymic, p.Surname, p.Suffix} {
		if part != "" {
			words = append(words, part)
		}
	}
	return strings.Join(words, " ")
}

// Language is a code from ISO 639, such as uk.
type Language string

var languageCode = regexp.MustCompile(`\A[a-z]{2,3}\z`)

// parseLanguage checks only the form of the code. It does not know which languages exist (ONT-045).
func parseLanguage(code string) (Language, error) {
	if !languageCode.MatchString(code) {
		return "", ErrLanguageMalformed
	}
	return Language(code), nil
}
