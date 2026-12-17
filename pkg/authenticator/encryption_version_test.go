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
		name        string
		provider    string
		data        string
		encrypted   bool
		encryptedV2 bool
	}{
		{"vpc v1", utils.VPC, "[vpc]\nencryption = true\ng2_api_key = \"k\"\n", true, false},
		{"vpc v2", utils.VPC, "[vpc]\nencryption_v2 = true\ng2_api_key = \"k\"\n", false, true},
		{"vpc plain", utils.VPC, "[vpc]\ng2_api_key = \"k\"\n", false, false},
		{"bluemix v1", utils.Bluemix, "[bluemix]\nencryption = true\niam_api_key = \"k\"\n", true, false},
		{"bluemix v2", utils.Bluemix, "[bluemix]\nencryption_v2 = true\niam_api_key = \"k\"\n", false, true},
		{"bluemix plain", utils.Bluemix, "[bluemix]\niam_api_key = \"k\"\n", false, false},
		{"softlayer v1", utils.Softlayer, "[softlayer]\nencryption = true\nsoftlayer_api_key = \"k\"\n", true, false},
		{"softlayer v2", utils.Softlayer, "[softlayer]\nencryption_v2 = true\nsoftlayer_api_key = \"k\"\n", false, true},
		{"softlayer plain", utils.Softlayer, "[softlayer]\nsoftlayer_api_key = \"k\"\n", false, false},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			a, authType, err := initAuthenticatorForStorageSecretStore(logger, tc.provider, tc.data)
			assert.NoError(t, err)
			assert.Equal(t, utils.DEFAULT, authType)
			assert.Equal(t, tc.encrypted, a.IsSecretEncrypted())
			assert.Equal(t, tc.encryptedV2, a.IsSecretEncryptedV2())
		})
	}
}
