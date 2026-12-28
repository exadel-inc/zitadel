package assets

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHandler_UploadLabelPolicyFont_MaxFileSize(t *testing.T) {
	h := new(Handler)
	assert.Equal(t, int64(3<<20), h.UploadDefaultLabelPolicyFont().MaxFileSize())
	assert.Equal(t, int64(3<<20), h.UploadOrgLabelPolicyFont().MaxFileSize())
}
