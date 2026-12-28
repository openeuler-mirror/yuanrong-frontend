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

// Package asyncinvocation -
package asyncinvocation

import "time"

// Async invocation status values.
const (
	// StatusPending indicates the async invocation is queued or pending.
	StatusPending = "pending"
	// StatusRunning indicates the async invocation is running.
	StatusRunning = "running"
	// StatusCompleted indicates the async invocation completed successfully.
	StatusCompleted = "completed"
	// StatusFailed indicates the async invocation failed.
	StatusFailed = "failed"
)

// AsyncResult represents the result of an asynchronous invocation.
type AsyncResult struct {
	RequestID   string            `json:"requestId"`
	Status      string            `json:"status"`
	StatusCode  int               `json:"statusCode,omitempty"`
	RespHeaders map[string]string `json:"respHeaders,omitempty"`
	RespBody    []byte            `json:"respBody,omitempty"`
	Error       string            `json:"error,omitempty"`
	CreatedAt   time.Time         `json:"createdAt"`
	CompletedAt *time.Time        `json:"completedAt,omitempty"`
	InstanceID  string            `json:"instanceId,omitempty"` // For distributed tracking
}
