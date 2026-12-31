// Package trees knows the list of trees, and who may read or change each one. It does not know what is inside a tree.
package trees

import (
	"errors"
	"regexp"
	"strings"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// The reasons to refuse a command or a question.
var (
	ErrNotFound          = errors.New("the tree does not exist, or the user is not a member")
	ErrNameEmpty         = errors.New("the name of the tree is empty")
	ErrLanguageMalformed = errors.New("the code of the language is malformed")
	ErrLanguagesEqual    = errors.New("the main and the second language are equal")
)

// Tree is one tree with its settings.
type Tree struct {
	ID   shared.ID
	Name string
	// Owner is one field and not a list, so a tree always has exactly one owner (TRE-001).
	Owner        shared.ID
	MainLanguage Language
	// SecondLanguage is nil when the user wants only one.
	SecondLanguage *Language
}

// New makes a tree that belongs to the user, or says why it can't.
func New(owner shared.ID, name, mainLanguage string, secondLanguage *string) (Tree, error) {
	tree := Tree{ID: shared.NewID(), Name: strings.TrimSpace(name), Owner: owner}
	if tree.Name == "" {
		return Tree{}, ErrNameEmpty
	}
	var err error
	if tree.MainLanguage, err = parseLanguage(mainLanguage); err != nil {
		return Tree{}, err
	}
	if secondLanguage != nil {
		second, err := parseLanguage(*secondLanguage)
		if err != nil {
			return Tree{}, err
		}
		if second == tree.MainLanguage {
			return Tree{}, ErrLanguagesEqual
		}
		tree.SecondLanguage = &second
	}
	return tree, nil
}

// Language is a code from ISO 639, such as uk.
type Language string

var languageCode = regexp.MustCompile(`\A[a-z]{2,3}\z`)

// parseLanguage checks only the form of the code. It does not know which languages exist.
func parseLanguage(code string) (Language, error) {
	if !languageCode.MatchString(code) {
		return "", ErrLanguageMalformed
	}
	return Language(code), nil
}
