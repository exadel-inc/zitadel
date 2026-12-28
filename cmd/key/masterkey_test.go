package key

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMasterKey_file(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantLen int
		wantErr error
	}{
		{
			name:    "within limit, ok",
			content: strings.Repeat("A", maxMasterKeyFileSize),
			wantLen: maxMasterKeyFileSize,
		},
		{
			name:    "exceeds limit, error",
			content: strings.Repeat("A", maxMasterKeyFileSize+1),
			wantErr: ErrMasterKeyFileLarge,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "masterkey")
			require.NoError(t, os.WriteFile(path, []byte(tt.content), 0o600))
			cmd := &cobra.Command{}
			AddMasterKeyFlag(cmd)
			require.NoError(t, cmd.ParseFlags([]string{"--" + flagMasterKey, path}))

			got, err := MasterKey(cmd)
			assert.ErrorIs(t, err, tt.wantErr)
			assert.Len(t, got, tt.wantLen)
		})
	}
}

func Test_checkSingleFlag(t *testing.T) {
	type args struct {
		masterKeyFile    string
		masterKeyFromArg string
		masterKeyFromEnv bool
	}
	tests := []struct {
		name    string
		args    args
		wantErr assert.ErrorAssertionFunc
	}{
		{
			"no values, error",
			args{
				masterKeyFile:    "",
				masterKeyFromArg: "",
				masterKeyFromEnv: false,
			},
			assert.Error,
		},
		{
			"multiple values, error",
			args{
				masterKeyFile:    "file",
				masterKeyFromArg: "masterkey",
				masterKeyFromEnv: true,
			},
			assert.Error,
		},
		{
			"only file, ok",
			args{
				masterKeyFile:    "file",
				masterKeyFromArg: "",
				masterKeyFromEnv: false,
			},
			assert.NoError,
		},
		{
			"only argument, ok",
			args{
				masterKeyFile:    "",
				masterKeyFromArg: "masterkey",
				masterKeyFromEnv: false,
			},
			assert.NoError,
		},
		{
			"only env, ok",
			args{
				masterKeyFile:    "",
				masterKeyFromArg: "",
				masterKeyFromEnv: true,
			},
			assert.NoError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.wantErr(t, checkSingleFlag(tt.args.masterKeyFile, tt.args.masterKeyFromArg, tt.args.masterKeyFromEnv), fmt.Sprintf("checkSingleFlag(%v, %v)", tt.args.masterKeyFile, tt.args.masterKeyFromArg))
		})
	}
}
