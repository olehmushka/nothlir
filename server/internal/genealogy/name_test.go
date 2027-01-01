package genealogy_test

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// example is one entry of testdata/names.json. The file is data, so that a second implementation can use it too (D0005).
type example struct {
	About string
	Type  string
	Forms []struct {
		Language, Full, Given, Patronymic, Surname, Prefix, Suffix string
		Original                                                   bool
	}
	Want  []struct{ Full, Script string }
	Shown map[string]string
	Error string
}

// reasons are the words for the errors in the examples.
var reasons = map[string]error{
	"":                   nil,
	"no form":            genealogy.ErrNoForm,
	"not one original":   genealogy.ErrNotOneOriginal,
	"no text":            genealogy.ErrFormEmpty,
	"unknown type":       genealogy.ErrNameTypeUnknown,
	"malformed language": genealogy.ErrLanguageMalformed,
}

// ONT-040, ONT-045, GEN-040, GEN-042
func TestNames(t *testing.T) {
	text, err := os.ReadFile("testdata/names.json")
	if err != nil {
		t.Fatal(err)
	}
	var examples []example
	if err := json.Unmarshal(text, &examples); err != nil {
		t.Fatal(err)
	}
	if len(examples) == 0 {
		t.Fatal("there are no examples")
	}
	for _, e := range examples {
		t.Run(e.About, func(t *testing.T) {
			want, known := reasons[e.Error]
			if !known {
				t.Fatalf("the example has an unknown error %q", e.Error)
			}
			var given []genealogy.NewForm
			for _, f := range e.Forms {
				given = append(given, genealogy.NewForm{
					Language: f.Language,
					FullName: f.Full,
					Parts: genealogy.Parts{
						GivenName: f.Given, Patronymic: f.Patronymic, Surname: f.Surname, Prefix: f.Prefix, Suffix: f.Suffix,
					},
					Original: f.Original,
				})
			}
			name, err := genealogy.NewName(e.Type, given)
			if !errors.Is(err, want) {
				t.Fatalf("error = %v, want %v", err, want)
			}
			if err != nil {
				if !reflect.DeepEqual(name, genealogy.Name{}) {
					t.Errorf("a refused name = %+v", name)
				}
				return
			}
			if string(name.Type) != e.Type || len(name.Forms) != len(e.Want) {
				t.Fatalf("name = %+v", name)
			}
			for i, form := range name.Forms {
				if form.FullName != e.Want[i].Full || string(form.Script) != e.Want[i].Script {
					t.Errorf("form %d = %q in %s, want %q in %s", i, form.FullName, form.Script, e.Want[i].Full, e.Want[i].Script)
				}
				if string(form.Language) != given[i].Language || form.Original != given[i].Original {
					t.Errorf("form %d = %+v, want the language and the mark of %+v", i, form, given[i])
				}
				if want := trimmed(given[i].Parts); form.Parts != want {
					t.Errorf("parts of form %d = %+v, want %+v", i, form.Parts, want)
				}
			}
			for language, want := range e.Shown {
				if got := name.In(genealogy.Language(language)).FullName; got != want {
					t.Errorf("shown in %s = %q, want %q", language, got, want)
				}
			}
		})
	}
}

func trimmed(p genealogy.Parts) genealogy.Parts {
	return genealogy.Parts{
		GivenName: strings.TrimSpace(p.GivenName), Patronymic: strings.TrimSpace(p.Patronymic),
		Surname: strings.TrimSpace(p.Surname), Prefix: strings.TrimSpace(p.Prefix), Suffix: strings.TrimSpace(p.Suffix),
	}
}

// A name is a claim, so it starts like every claim (D0010).
func TestANewNameIsAnOpenClaim(t *testing.T) {
	forms := []genealogy.NewForm{{Language: "en", FullName: "Olena Koval", Original: true}}
	first, err := genealogy.NewName("birth", forms)
	if err != nil {
		t.Fatal(err)
	}
	second, err := genealogy.NewName("birth", forms)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == (shared.ID{}) || first.ID == second.ID {
		t.Errorf("IDs = %s and %s, want two different ones", first.ID, second.ID)
	}
	if first.Status != genealogy.Open || first.Version != 1 {
		t.Errorf("status = %s, version = %d, want open and 1", first.Status, first.Version)
	}
}
