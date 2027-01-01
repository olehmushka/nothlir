package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
)

// healthTimeout is how long the database may take to answer a health request.
const healthTimeout = 2 * time.Second

// Database is what the health answer needs to know about the database.
type Database interface {
	// Ping returns an error if the database does not answer.
	Ping(ctx context.Context) error
}

// Trees answers the messages about trees. Each context adds an interface like this one.
type Trees interface {
	ListTrees(ctx context.Context, request api.ListTreesRequestObject) (api.ListTreesResponseObject, error)
	CreateTree(ctx context.Context, request api.CreateTreeRequestObject) (api.CreateTreeResponseObject, error)
	GetTree(ctx context.Context, request api.GetTreeRequestObject) (api.GetTreeResponseObject, error)
	ChangeTree(ctx context.Context, request api.ChangeTreeRequestObject) (api.ChangeTreeResponseObject, error)
}

// People answers the messages about people.
type People interface {
	ListPeople(ctx context.Context, request api.ListPeopleRequestObject) (api.ListPeopleResponseObject, error)
	AddPerson(ctx context.Context, request api.AddPersonRequestObject) (api.AddPersonResponseObject, error)
	GetFirstPerson(ctx context.Context, request api.GetFirstPersonRequestObject) (api.GetFirstPersonResponseObject, error)
	ChooseFirstPerson(ctx context.Context, request api.ChooseFirstPersonRequestObject) (api.ChooseFirstPersonResponseObject, error)
	GetPerson(ctx context.Context, request api.GetPersonRequestObject) (api.GetPersonResponseObject, error)
	GetLinks(ctx context.Context, request api.GetLinksRequestObject) (api.GetLinksResponseObject, error)
	GetPaths(ctx context.Context, request api.GetPathsRequestObject) (api.GetPathsResponseObject, error)
	DeletePerson(ctx context.Context, request api.DeletePersonRequestObject) (api.DeletePersonResponseObject, error)
	ListDeletedPeople(ctx context.Context, request api.ListDeletedPeopleRequestObject) (api.ListDeletedPeopleResponseObject, error)
	RestorePerson(ctx context.Context, request api.RestorePersonRequestObject) (api.RestorePersonResponseObject, error)
	RemoveNamesAndSex(ctx context.Context, request api.RemoveNamesAndSexRequestObject) (api.RemoveNamesAndSexResponseObject, error)
	AddName(ctx context.Context, request api.AddNameRequestObject) (api.AddNameResponseObject, error)
	ChangeName(ctx context.Context, request api.ChangeNameRequestObject) (api.ChangeNameResponseObject, error)
	DeleteName(ctx context.Context, request api.DeleteNameRequestObject) (api.DeleteNameResponseObject, error)
	ChooseMainName(ctx context.Context, request api.ChooseMainNameRequestObject) (api.ChooseMainNameResponseObject, error)
	ChangeSex(ctx context.Context, request api.ChangeSexRequestObject) (api.ChangeSexResponseObject, error)
	AddParentage(ctx context.Context, request api.AddParentageRequestObject) (api.AddParentageResponseObject, error)
	ChangeParentage(ctx context.Context, request api.ChangeParentageRequestObject) (api.ChangeParentageResponseObject, error)
	DeleteParentage(ctx context.Context, request api.DeleteParentageRequestObject) (api.DeleteParentageResponseObject, error)
	AddRelative(ctx context.Context, request api.AddRelativeRequestObject) (api.AddRelativeResponseObject, error)
	AddUnion(ctx context.Context, request api.AddUnionRequestObject) (api.AddUnionResponseObject, error)
	ChangeUnionKind(ctx context.Context, request api.ChangeUnionKindRequestObject) (api.ChangeUnionKindResponseObject, error)
	DeleteUnion(ctx context.Context, request api.DeleteUnionRequestObject) (api.DeleteUnionResponseObject, error)
}

// Kinship answers the messages about how people are related.
type Kinship interface {
	GetTreeView(ctx context.Context, request api.GetTreeViewRequestObject) (api.GetTreeViewResponseObject, error)
	GetRelatives(ctx context.Context, request api.GetRelativesRequestObject) (api.GetRelativesResponseObject, error)
}

// NewHandler returns all addresses that the server answers. Without a web client, it answers only the API.
func NewHandler(database Database, trees Trees, people People, kinship Kinship, client *WebClient) http.Handler {
	messages := newAPIHandler(apiServer{Trees: trees, People: people, Kinship: kinship, database: database})
	pages := http.NewServeMux()
	if client != nil {
		client.register(pages)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isAPI(r.URL.Path) {
			messages.ServeHTTP(w, r)
			return
		}
		pages.ServeHTTP(w, r)
	})
}

// apiServer answers the messages of api/openapi.yaml.
type apiServer struct {
	Trees
	People
	Kinship
	database Database
}

func (s apiServer) GetHealth(ctx context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	if err := s.database.Ping(ctx); err != nil {
		slog.Warn("database unavailable", "error", err)
		return api.GetHealth503JSONResponse{Status: api.DatabaseUnavailable}, nil
	}
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}
