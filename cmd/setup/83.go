package setup

import (
	"context"
	_ "embed"

	"github.com/zitadel/zitadel/internal/database"
	"github.com/zitadel/zitadel/internal/eventstore"
)

var (
	//go:embed 83.sql
	addSAMLLogoutBinding string
)

type IDPTemplate6SAMLLogoutBinding struct {
	dbClient *database.DB
}

func (mig *IDPTemplate6SAMLLogoutBinding) Execute(ctx context.Context, _ eventstore.Event) error {
	_, err := mig.dbClient.ExecContext(ctx, addSAMLLogoutBinding)
	return err
}

func (mig *IDPTemplate6SAMLLogoutBinding) String() string {
	return "83_idp_templates6_add_saml_logout_binding"
}
