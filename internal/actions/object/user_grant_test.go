package object

import (
	"context"
	"testing"

	"github.com/dop251/goja"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/zitadel/zitadel/internal/actions"
	"github.com/zitadel/zitadel/internal/query"
)

func TestUserGrantsFromSlice_OrgNames(t *testing.T) {
	runtime := goja.New()
	runtime.SetFieldNameMapper(goja.UncapFieldNameMapper())
	c := &actions.FieldConfig{Runtime: runtime}

	grants := UserGrantsFromSlice(context.Background(), nil, c, []query.UserGrant{{
		ResourceOwner:         "grantOrgID",
		OrgName:               "grant org",
		UserResourceOwner:     "userOrgID",
		UserResourceOwnerName: "user org",
	}})
	require.NoError(t, runtime.Set("grants", grants))

	got, err := runtime.RunString(`[grants.grants[0].userResourceOwnerName, grants.grants[0].userGrantResourceOwnerName]`)
	require.NoError(t, err)
	assert.Equal(t, []interface{}{"user org", "grant org"}, got.Export())
}
