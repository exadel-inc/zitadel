package setup

import (
	"context"
	_ "embed"

	"github.com/zitadel/zitadel/internal/database"
	"github.com/zitadel/zitadel/internal/eventstore"
)

var (
	//go:embed 83.sql
	addJWTClockSkewAndMaxAge string
)

type JWTProviderAddClockSkewAndMaxAgeColumns struct {
	dbClient *database.DB
}

func (mig *JWTProviderAddClockSkewAndMaxAgeColumns) Execute(ctx context.Context, _ eventstore.Event) error {
	_, err := mig.dbClient.ExecContext(ctx, addJWTClockSkewAndMaxAge)
	return err
}

func (mig *JWTProviderAddClockSkewAndMaxAgeColumns) String() string {
	return "83_idp_templates6_jwt_add_clock_skew_and_max_age"
}
