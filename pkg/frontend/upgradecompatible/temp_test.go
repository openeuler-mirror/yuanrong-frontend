/*
 * Copyright (c) Huawei Technologies Co., Ltd. 2026. All rights reserved.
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

// Package upgradecompatible -
package upgradecompatible

import "testing"

func TestIsLiteSchedulerEnabled(t *testing.T) {
	t.Setenv(LiteSchedulerEnableEnv, "true")
	if !IsLiteSchedulerEnabled() {
		t.Fatal("expected LiteScheduler to be enabled")
	}
	t.Setenv(LiteSchedulerEnableEnv, "false")
	if IsLiteSchedulerEnabled() {
		t.Fatal("expected LiteScheduler to be disabled")
	}
	t.Setenv(LiteSchedulerEnableEnv, "invalid")
	if IsLiteSchedulerEnabled() {
		t.Fatal("expected an invalid value to preserve the disabled default")
	}
}
