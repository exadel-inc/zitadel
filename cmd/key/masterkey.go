package key

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

const (
	flagMasterKey      = "masterkeyFile"
	flagMasterKeyShort = "m"
	flagMasterKeyArg   = "masterkey"
	flagMasterKeyEnv   = "masterkeyFromEnv"
	envMasterKey       = "ZITADEL_MASTERKEY"

	// maxMasterKeyFileSize limits how much of the masterkey file is read.
	maxMasterKeyFileSize = 1 << 20 // 1 MiB
)

var (
	ErrNotSingleFlag      = errors.New("masterkey must either be provided by file path, value or environment variable")
	ErrMasterKeyFileLarge = fmt.Errorf("masterkey file must not exceed %d bytes", maxMasterKeyFileSize)
)

func AddMasterKeyFlag(cmd *cobra.Command) {
	if cmd.PersistentFlags().Lookup(flagMasterKey) != nil {
		return
	}
	cmd.PersistentFlags().StringP(flagMasterKey, flagMasterKeyShort, "", "path to the masterkey for en/decryption keys")
	cmd.PersistentFlags().String(flagMasterKeyArg, "", "masterkey as argument for en/decryption keys")
	cmd.PersistentFlags().Bool(flagMasterKeyEnv, false, "read masterkey for en/decryption keys from environment variable (ZITADEL_MASTERKEY)")
}

func MasterKey(cmd *cobra.Command) (string, error) {
	masterKeyFile, _ := cmd.Flags().GetString(flagMasterKey)
	masterKeyFromArg, _ := cmd.Flags().GetString(flagMasterKeyArg)
	masterKeyFromEnv, _ := cmd.Flags().GetBool(flagMasterKeyEnv)
	if err := checkSingleFlag(masterKeyFile, masterKeyFromArg, masterKeyFromEnv); err != nil {
		return "", err
	}
	if masterKeyFromArg != "" {
		return masterKeyFromArg, nil
	}
	if masterKeyFromEnv {
		return os.Getenv(envMasterKey), nil
	}
	return readMasterKeyFile(masterKeyFile)
}

func readMasterKeyFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxMasterKeyFileSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxMasterKeyFileSize {
		return "", ErrMasterKeyFileLarge
	}
	return string(data), nil
}

func checkSingleFlag(masterKeyFile, masterKeyFromArg string, masterKeyFromEnv bool) error {
	var flags int
	if masterKeyFile != "" {
		flags++
	}
	if masterKeyFromArg != "" {
		flags++
	}
	if masterKeyFromEnv {
		flags++
	}
	if flags != 1 {
		return ErrNotSingleFlag
	}
	return nil
}
