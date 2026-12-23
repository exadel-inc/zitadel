package key

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

func TestMasterKey_fileTrimsWhitespace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "masterkey")
	require.NoError(t, os.WriteFile(path, []byte(" MasterkeyNeedsToHave32Characters\r\n"), 0o600))
	cmd := &cobra.Command{}
	AddMasterKeyFlag(cmd)
	require.NoError(t, cmd.ParseFlags([]string{"--" + flagMasterKey, path}))

	got, err := MasterKey(cmd)
	require.NoError(t, err)
	assert.Equal(t, "MasterkeyNeedsToHave32Characters", got)
}
