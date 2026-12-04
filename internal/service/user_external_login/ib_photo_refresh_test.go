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

import (
	"context"
	"errors"
	"testing"

	"github.com/apache/answer/internal/entity"
	usercommon "github.com/apache/answer/internal/service/user_common"
)

// Embedding the interfaces keeps the fakes small: a method the test does not
// implement panics if it is ever called.
type fakeUsers struct {
	usercommon.UserRepo
	users   map[string]*entity.User
	updates int
}

func (f *fakeUsers) GetByUserID(_ context.Context, id string) (*entity.User, bool, error) {
	u, ok := f.users[id]
	return u, ok, nil
}

func (f *fakeUsers) UpdateInfo(_ context.Context, u *entity.User) error {
	f.updates++
	f.users[u.ID] = u
	return nil
}

type fakeLogins struct {
	UserExternalLoginRepo
	logins []*entity.UserExternalLogin
}

func (f fakeLogins) ListByProvider(_ context.Context, provider string) ([]*entity.UserExternalLogin, error) {
	return f.logins, nil
}

type fakeRefresher map[string]string

func (f fakeRefresher) IbRefreshPhoto(_ context.Context, _, sicil string) (string, error) {
	if v, ok := f[sicil]; ok {
		return v, nil
	}
	return "", errors.New("servis kapalı")
}

func TestIbRefreshPhotos(t *testing.T) {
	old := `{"type":"custom","gravatar":"","custom":"/uploads/avatar/eski.png"}`
	users := &fakeUsers{users: map[string]*entity.User{
		"1": {ID: "1", Username: "1111111", Avatar: old},
		"2": {ID: "2", Username: "2222222", Avatar: old},
		"3": {ID: "3", Username: "3333333", Avatar: old},
		"4": {ID: "4", Username: "4444444", Avatar: old, Status: entity.UserStatusDeleted},
	}}
	logins := fakeLogins{}
	for _, id := range []string{"1", "2", "3", "4", "5"} {
		logins.logins = append(logins.logins, &entity.UserExternalLogin{UserID: id})
	}
	us := &UserExternalLoginService{userRepo: users, userExternalLoginRepo: logins}
	refresher := fakeRefresher{
		"1111111": "/answer/api/v1/ib-ldap/foto/1111111-ab", // resim geldi
		"2222222": ibAvatarDefault,                          // resim yok
		"4444444": "/answer/api/v1/ib-ldap/foto/4444444-cd", // silinmiş kullanıcı
	}

	updated, failed := us.ibRefreshPhotos(context.Background(), refresher, "ldap", "http://foto")
	if updated != 2 || failed != 1 {
		t.Fatalf("updated %d, failed %d", updated, failed)
	}
	if got := users.users["1"].Avatar; got != ibAvatarJSON("/answer/api/v1/ib-ldap/foto/1111111-ab") {
		t.Errorf("1: %s", got)
	}
	if got := users.users["2"].Avatar; got != ibAvatarJSON(ibAvatarDefault) {
		t.Errorf("2: %s", got)
	}
	if got := users.users["3"].Avatar; got != old {
		t.Errorf("servis hatasında resim değişti: %s", got)
	}
	if got := users.users["4"].Avatar; got != old {
		t.Errorf("silinmiş kullanıcı güncellendi: %s", got)
	}

	// İkinci çalıştırma yazmaz: değer zaten aynı.
	users.updates = 0
	us.ibRefreshPhotos(context.Background(), refresher, "ldap", "http://foto")
	if users.updates != 0 {
		t.Errorf("değişmeyen resim yeniden yazıldı: %d", users.updates)
	}
}

// Servis hep hata verirse beş denemeden sonra durur.
func TestIbRefreshPhotosStopsWhenServiceIsDown(t *testing.T) {
	users := &fakeUsers{users: map[string]*entity.User{}}
	logins := fakeLogins{}
	for i := 0; i < 20; i++ {
		id := string(rune('a' + i))
		users.users[id] = &entity.User{ID: id, Username: id}
		logins.logins = append(logins.logins, &entity.UserExternalLogin{UserID: id})
	}
	us := &UserExternalLoginService{userRepo: users, userExternalLoginRepo: logins}
	_, failed := us.ibRefreshPhotos(context.Background(), fakeRefresher{}, "ldap", "http://foto")
	if failed != ibRefreshMaxFailures {
		t.Errorf("failed = %d", failed)
	}
}

func TestIbRefreshPhotosIgnoresUnusableAddress(t *testing.T) {
	us := &UserExternalLoginService{}
	for _, base := range []string{"", "  ", "foto-servisi", "https://www.gravatar.com/avatar/"} {
		if us.IbRefreshPhotos(base) {
			t.Errorf("%q adresiyle başladı", base)
		}
	}
}
