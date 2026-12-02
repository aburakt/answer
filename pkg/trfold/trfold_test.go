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

package trfold

import (
	"strings"
	"testing"
)

func TestFold(t *testing.T) {
	same := [][]string{
		{"İSTANBUL", "istanbul", "İstanbul", "ISTANBUL", "ıstanbul"},
		{"ISPARTA", "ısparta", "Isparta", "isparta"},
		{"ŞÜKRÜ", "şükrü", "Şükrü"},
		{"ÇAĞRI", "çağrı", "Çağrı", "çağri"},
		{"ÖĞRETMEN", "öğretmen"},
		{"LDAP", "ldap", "Ldap"},
	}
	for _, group := range same {
		want := Fold(group[0])
		for _, s := range group[1:] {
			if got := Fold(s); got != want {
				t.Errorf("Fold(%q) = %q, Fold(%q) = %q", s, got, group[0], want)
			}
		}
	}
	if Fold("şükrü") == Fold("sukru") {
		t.Error("ş/ü must stay different from s/u")
	}
}

func TestSQLMatchesFold(t *testing.T) {
	got := SQL("title")
	if !strings.HasPrefix(got, "LOWER(REPLACE(") || !strings.Contains(got, "(title, 'İ', 'i')") {
		t.Errorf("unexpected expression: %s", got)
	}
	if strings.Contains(got, "?") {
		t.Error("expression must not contain a placeholder")
	}
}
