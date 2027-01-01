package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// These two find the links from both of their ends, and each end has its own index. They look for the links of one person
// after another. With one condition for all people, PostgreSQL sometimes reads all links of the tree instead (MAP-007).
// OFFSET 0 changes nothing in the result, but PostgreSQL then keeps this order.
const (
	selectParentagesOf = `SELECT DISTINCT links.*
		FROM unnest($2::uuid[]) AS wanted (person) CROSS JOIN LATERAL (
			SELECT id, status, version, kind, child, parent, position FROM nothlir.current_parentages WHERE tree = $1 AND child = wanted.person
			UNION ALL
			SELECT id, status, version, kind, child, parent, position FROM nothlir.current_parentages WHERE tree = $1 AND parent = wanted.person
			OFFSET 0
		) AS links
		ORDER BY position`
	selectUnionsOf = selectUnions + `
		WHERE unions.tree = $1 AND unions.id IN (
			SELECT links.id FROM unnest($2::uuid[]) AS wanted (person) CROSS JOIN LATERAL (
				SELECT id FROM nothlir.current_unions WHERE tree = $1 AND first_partner = wanted.person
				UNION ALL
				SELECT id FROM nothlir.current_unions WHERE tree = $1 AND second_partner = wanted.person
				OFFSET 0
			) AS links
		)
		ORDER BY unions.position`
)

// LinksOf returns all links that have at least one of these people, each one once. Both lists are in the order in which
// the links were added.
func (s *Store) LinksOf(ctx context.Context, tree shared.ID, people []shared.ID) ([]genealogy.Parentage, []genealogy.Union, error) {
	connection := s.database.Connection(ctx)
	rows, _ := connection.Query(ctx, selectParentagesOf, tree, people)
	parentages, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (genealogy.Parentage, error) {
		var link genealogy.Parentage
		return link, row.Scan(&link.ID, &link.Status, &link.Version, &link.Kind, &link.Child, &link.Parent, nil)
	})
	if err != nil {
		return nil, nil, fmt.Errorf("cannot read the parentages: %w", err)
	}
	rows, _ = connection.Query(ctx, selectUnionsOf, tree, people)
	unions, err := pgx.CollectRows(rows, scanUnion)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot read the unions: %w", err)
	}
	return parentages, unions, nil
}
