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

// Package trfold makes text comparison case-insensitive in a way that is right
// for Turkish and the same on every database.
//
// ib: PostgreSQL LIKE is case-sensitive, and lower() depends on the database
// locale (with "C" it only lowers ASCII, with a non-Turkish locale it turns I
// into i but leaves İ alone). So both sides are folded by hand: the search term
// in Go with Fold, the column in SQL with SQL. Folding is deliberately loose
// for the i family: İ, I, ı and i all become i, so "ISPARTA", "ısparta" and
// "isparta" find each other, and so do "İstanbul" and "ISTANBUL".
package trfold

import "strings"

// pairs is applied in order, before the general lower; both Fold and SQL use it,
// so the two sides always agree.
var pairs = [][2]string{
	{"İ", "i"}, {"I", "i"}, {"ı", "i"},
	{"Ş", "ş"}, {"Ğ", "ğ"}, {"Ü", "ü"}, {"Ö", "ö"}, {"Ç", "ç"},
	{"Â", "â"}, {"Î", "î"}, {"Û", "û"},
}

var replacer = func() *strings.Replacer {
	args := make([]string, 0, len(pairs)*2)
	for _, p := range pairs {
		args = append(args, p[0], p[1])
	}
	return strings.NewReplacer(args...)
}()

// Fold returns s in the folded form that SQL(column) produces in the database.
func Fold(s string) string {
	return strings.ToLower(replacer.Replace(s))
}

// SQL wraps a column (or any SQL expression) so that its value is folded the
// same way as Fold. It uses only REPLACE and LOWER, which behave the same on
// PostgreSQL, MySQL and SQLite for the characters handled here.
func SQL(column string) string {
	expr := column
	for _, p := range pairs {
		expr = "REPLACE(" + expr + ", '" + p[0] + "', '" + p[1] + "')"
	}
	return "LOWER(" + expr + ")"
}
