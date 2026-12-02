/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * "License"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

package user_external_login

import "testing"

// ib: "no picture" from the connector must reset the stored avatar, not be
// saved as a broken custom path.
func TestIbAvatarJSON(t *testing.T) {
	if got := ibAvatarJSON(ibAvatarDefault); got != `{"type":"default","gravatar":"","custom":""}` {
		t.Errorf("default = %s", got)
	}
	if got := ibAvatarJSON("/answer/api/v1/ib-ldap/foto/1-ab"); got != `{"type":"custom","gravatar":"","custom":"/answer/api/v1/ib-ldap/foto/1-ab"}` {
		t.Errorf("custom = %s", got)
	}
}
