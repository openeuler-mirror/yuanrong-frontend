/*
 * Copyright (c) Huawei Technologies Co., Ltd. 2025. All rights reserved.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Package etcd3 -
package etcd3

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetETCDTLSConfig(t *testing.T) {
	t.Run("etcdConfig", func(t *testing.T) {
		SetETCDTLSConfig(nil)

		etcdConfig := &EtcdConfig{}

		SetETCDTLSConfig(etcdConfig)

		assert.Equal(t, etcdCaFile, etcdConfig.CaFile, "CaFile should be set correctly")
		assert.Equal(t, etcdCertFile, etcdConfig.CertFile, "CertFile should be set correctly")
		assert.Equal(t, etcdKeyFile, etcdConfig.KeyFile, "KeyFile should be set correctly")
		assert.Equal(t, etcdPassphraseFile, etcdConfig.PassphraseFile, "PassphraseFile should be set correctly")
	})
}
