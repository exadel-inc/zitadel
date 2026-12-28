package system

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/zitadel/zitadel/internal/command"
	"github.com/zitadel/zitadel/internal/repository/limits"
	"github.com/zitadel/zitadel/pkg/grpc/system"
)

func TestSetInstanceLimitsPbToCommand_LDAPIDPs(t *testing.T) {
	tests := []struct {
		name string
		req  *system.SetLimitsRequest
		want *command.SetLimits
	}{
		{
			name: "not set",
			req:  &system.SetLimitsRequest{},
			want: &command.SetLimits{},
		},
		{
			name: "unlimited",
			req:  &system.SetLimitsRequest{LdapIdps: &system.Limit{}},
			want: &command.SetLimits{LDAPIDPs: &limits.Limit{}},
		},
		{
			name: "disabled and limited",
			req:  &system.SetLimitsRequest{LdapIdps: &system.Limit{ResourceDisabled: true, Limit: 3}},
			want: &command.SetLimits{LDAPIDPs: &limits.Limit{ResourceDisabled: true, Limit: 3}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, setInstanceLimitsPbToCommand(tt.req))
		})
	}
}
