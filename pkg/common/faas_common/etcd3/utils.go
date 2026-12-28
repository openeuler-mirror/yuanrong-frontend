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

import "time"

const (
	// etcdDialTimeout is the timeout for establishing a connection.
	etcdDialTimeout = 20 * time.Second

	// etcdKeepaliveTime is the time after which client pings the server to see if
	// the connection is alive.
	etcdKeepaliveTime = 30 * time.Second

	// etcdKeepaliveTimeout is the time that the client waits for a response for the
	// keep-alive probe.
	etcdKeepaliveTimeout = 10 * time.Second

	etcdCaFile = "/home/snuser/resource/etcd/ca.crt"

	etcdCertFile = "/home/snuser/resource/etcd/client.crt"

	etcdKeyFile = "/home/snuser/resource/etcd/client.key"

	etcdPassphraseFile = "/home/snuser/resource/etcd/passphrase"
)

// SetETCDTLSConfig -
func SetETCDTLSConfig(etcdConfig *EtcdConfig) {
	if etcdConfig == nil {
		return
	}
	etcdConfig.CaFile = etcdCaFile
	etcdConfig.CertFile = etcdCertFile
	etcdConfig.KeyFile = etcdKeyFile
	etcdConfig.PassphraseFile = etcdPassphraseFile
}
