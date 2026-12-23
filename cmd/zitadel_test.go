package cmd

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTimeZoneFromEnv(t *testing.T) {
	if os.Getenv("ZITADEL_TEST_TZ_CHILD") == "1" {
		name, offset := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).Local().Zone()
		assert.Equal(t, "CET", name)
		assert.Equal(t, 3600, offset)
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestTimeZoneFromEnv$")
	cmd.Env = append(os.Environ(), "ZITADEL_TEST_TZ_CHILD=1", "TZ=Europe/Zurich", "ZONEINFO="+t.TempDir())
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}
