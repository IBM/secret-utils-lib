/**
 * Copyright 2022, 2026 IBM Corp.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package authenticator

import (
	"testing"

	"github.com/IBM/secret-utils-lib/pkg/utils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestInitAuthenticatorForStorageSecretStoreEncryptionFlags(t *testing.T) {
	logger := zap.NewNop()
	testcases := []struct {
		name              string
		provider          string
		data              string
		encrypted         bool
		encryptionVersion string
	}{
		{"vpc v1 legacy", utils.VPC, "[vpc]\nencryption = true\ng2_api_key = \"k\"\n", true, ""},
		{"vpc v2", utils.VPC, "[vpc]\nencryption_version = \"v2\"\ng2_api_key = \"k\"\n", false, "v2"},
		{"vpc v1 versioned", utils.VPC, "[vpc]\nencryption_version = \"v1\"\ng2_api_key = \"k\"\n", false, "v1"},
		{"vpc plain", utils.VPC, "[vpc]\ng2_api_key = \"k\"\n", false, ""},
		{"bluemix v1 legacy", utils.Bluemix, "[bluemix]\nencryption = true\niam_api_key = \"k\"\n", true, ""},
		{"bluemix v2", utils.Bluemix, "[bluemix]\nencryption_version = \"v2\"\niam_api_key = \"k\"\n", false, "v2"},
		{"bluemix plain", utils.Bluemix, "[bluemix]\niam_api_key = \"k\"\n", false, ""},
		{"softlayer v1 legacy", utils.Softlayer, "[softlayer]\nencryption = true\nsoftlayer_api_key = \"k\"\n", true, ""},
		{"softlayer v2", utils.Softlayer, "[softlayer]\nencryption_version = \"v2\"\nsoftlayer_api_key = \"k\"\n", false, "v2"},
		{"softlayer plain", utils.Softlayer, "[softlayer]\nsoftlayer_api_key = \"k\"\n", false, ""},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			a, authType, err := initAuthenticatorForStorageSecretStore(logger, tc.provider, tc.data)
			assert.NoError(t, err)
			assert.Equal(t, utils.DEFAULT, authType)
			assert.Equal(t, tc.encrypted, a.IsSecretEncrypted())
			assert.Equal(t, tc.encryptionVersion, a.GetEncryptionVersion())
		})
	}
}
