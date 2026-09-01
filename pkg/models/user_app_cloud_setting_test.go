package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultTagFilterApplicationCloudSettingType(t *testing.T) {
	settingType, exists := ALL_ALLOWED_CLOUD_SYNC_APP_SETTING_KEY_TYPES["statistics.defaultTagFilter"]

	assert.True(t, exists)
	assert.Equal(t, USER_APPLICATION_CLOUD_SETTING_TYPE_STRING_BOOLEAN_MAP, settingType)
}
