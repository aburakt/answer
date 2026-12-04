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
	"strings"
	"sync/atomic"

	"github.com/apache/answer/internal/entity"
	"github.com/apache/answer/plugin"
	"github.com/segmentfault/pacman/log"
)

// ib: bulk profile photo refresh.
//
// The ib-ldap connector fetches a user's photo at every login. When an admin
// sets the photo service address (Admin > Users > Settings), IbRefreshPhotos
// does the same for every existing directory user at once, so nobody has to
// log in again for the old (migrated) picture to be replaced.

// ibPhotoRefresher is implemented by the ib-ldap connector (plugins/ib-ldap
// foto.go). The reply is the avatar path, ibAvatarDefault for "no picture", or
// "" when the address is not usable; an error means the service could not be
// reached and the user's avatar is left as it is.
type ibPhotoRefresher interface {
	IbRefreshPhoto(ctx context.Context, base, sicil string) (string, error)
}

// ibRefreshMaxFailures stops a run when the service keeps failing, instead of
// waiting for a timeout on every user.
const ibRefreshMaxFailures = 5

var ibPhotoRefreshRunning atomic.Bool

// IbRefreshPhotos starts the refresh in the background and reports whether it
// started: not when base is empty, no enabled connector can fetch photos, or a
// run is already going on.
func (us *UserExternalLoginService) IbRefreshPhotos(base string) bool {
	base = strings.TrimSpace(base)
	// Same rule as the connector: the gravatar.com default left by the
	// installation is not a photo service.
	lower := strings.ToLower(base)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") ||
		strings.Contains(lower, "gravatar.com") {
		return false
	}
	var (
		refresher ibPhotoRefresher
		provider  string
	)
	_ = plugin.CallConnector(func(c plugin.Connector) error {
		if r, ok := c.(ibPhotoRefresher); ok && refresher == nil {
			refresher, provider = r, c.ConnectorSlugName()
		}
		return nil
	})
	if refresher == nil || !ibPhotoRefreshRunning.CompareAndSwap(false, true) {
		return false
	}
	go func() {
		defer ibPhotoRefreshRunning.Store(false)
		us.ibRefreshPhotos(context.Background(), refresher, provider, base)
	}()
	return true
}

func (us *UserExternalLoginService) ibRefreshPhotos(ctx context.Context, refresher ibPhotoRefresher,
	provider, base string) (updated, failed int) {
	logins, err := us.userExternalLoginRepo.ListByProvider(ctx, provider)
	if err != nil {
		log.Errorf("ib: photo refresh: users not listed: %v", err)
		return 0, 0
	}
	log.Infof("ib: photo refresh started for %d users", len(logins))
	failedInRow := 0
	for _, login := range logins {
		userInfo, exist, err := us.userRepo.GetByUserID(ctx, login.UserID)
		if err != nil || !exist || userInfo.Status == entity.UserStatusDeleted {
			continue
		}
		// The connector keeps the username equal to the directory name (sicil).
		avatar, err := refresher.IbRefreshPhoto(ctx, base, userInfo.Username)
		if err != nil {
			failed++
			failedInRow++
			if failedInRow >= ibRefreshMaxFailures {
				log.Warnf("ib: photo refresh stopped after %d failures in a row: %v", failedInRow, err)
				break
			}
			continue
		}
		failedInRow = 0
		if avatar == "" {
			continue
		}
		if value := ibAvatarJSON(avatar); userInfo.Avatar != value {
			userInfo.Avatar = value
			if err := us.userRepo.UpdateInfo(ctx, userInfo); err != nil {
				log.Error(err)
				continue
			}
			updated++
		}
	}
	log.Infof("ib: photo refresh finished: %d of %d users updated, %d failed", updated, len(logins), failed)
	return updated, failed
}
