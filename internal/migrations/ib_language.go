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

package migrations

import (
	"encoding/json"
	"fmt"

	"github.com/apache/answer/internal/base/constant"
	"github.com/apache/answer/internal/entity"
	"xorm.io/xorm"
)

// IbLanguage is the only interface language of the fork: the forum is Turkish
// and tr_TR is the only complete translation. The frontend, the request
// middleware and the notifications all use it, whatever a browser or a stored
// preference says.
const IbLanguage = "tr_TR"

// syncIbLanguage makes the stored settings agree with that: the site interface
// language becomes tr_TR and every user's language preference is cleared
// (empty means "the site's language"). Users cannot choose a language any more,
// so a value left from the old version or an English browser would otherwise
// keep e-mails and notifications in English. It is idempotent and never fails
// the upgrade.
func syncIbLanguage(x *xorm.Engine) {
	site := &entity.SiteInfo{}
	if ok, err := x.Where("type = ?", constant.SiteTypeInterfaceSettings).Get(site); err != nil {
		fmt.Printf("[migrate] ib: interface settings not read: %s\n", err.Error())
	} else if ok {
		content := map[string]any{}
		if err := json.Unmarshal([]byte(site.Content), &content); err != nil {
			content = map[string]any{}
		}
		if content["language"] != IbLanguage {
			content["language"] = IbLanguage
			raw, _ := json.Marshal(content)
			if _, err := x.ID(site.ID).Cols("content").Update(&entity.SiteInfo{Content: string(raw)}); err != nil {
				fmt.Printf("[migrate] ib: interface language not updated: %s\n", err.Error())
			} else {
				fmt.Printf("[migrate] ib: interface language set to %s\n", IbLanguage)
			}
		}
	}

	n, err := x.Where("language <> ''").Cols("language").Update(&entity.User{Language: ""})
	if err != nil {
		fmt.Printf("[migrate] ib: user languages not reset: %s\n", err.Error())
		return
	}
	if n > 0 {
		fmt.Printf("[migrate] ib: language preference of %d users reset to the site language\n", n)
	}
}
