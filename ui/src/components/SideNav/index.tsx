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

import { FC, ReactElement } from 'react';
import { Nav, OverlayTrigger, Tooltip } from 'react-bootstrap';
import { NavLink, useLocation, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';

import classnames from 'classnames';

import { loggedUserInfoStore, sideNavStore, aiControlStore } from '@/stores';
import { Icon, PluginRender } from '@/components';
import { PluginType } from '@/utils/pluginKit';
import request from '@/utils/request';

import './index.scss';

interface Props {
  // ib: masaüstünde dar görünüm: yalnız ikonlar, adlar tooltip'te.
  collapsed?: boolean;
  onToggle?: () => void;
}

const Index: FC<Props> = ({ collapsed = false, onToggle }) => {
  const { t } = useTranslation();
  const { pathname } = useLocation();
  const { user: userInfo } = loggedUserInfoStore();
  const { can_revision, revision } = sideNavStore();
  const { ai_enabled } = aiControlStore();
  const navigate = useNavigate();

  // ib: dar görünümde ad tooltip olarak gösterilir, ekran okuyucu için
  // aria-label ile de verilir.
  const withTip = (label: string, link: ReactElement) =>
    collapsed ? (
      <OverlayTrigger
        placement="right"
        overlay={<Tooltip className="ib-side-tip">{label}</Tooltip>}>
        {link}
      </OverlayTrigger>
    ) : (
      link
    );
  const iconClass = collapsed ? '' : 'me-2';
  const reviewCount = revision > 99 ? '99+' : revision > 0 ? revision : '';

  return (
    <Nav
      variant="pills"
      className={classnames('flex-column', { 'ib-side-collapsed': collapsed })}
      id="sideNav">
      {onToggle && (
        <button
          type="button"
          className="nav-link ib-side-toggle"
          aria-expanded={!collapsed}
          aria-controls="sideNav"
          aria-label={t(
            collapsed ? 'header.nav.expand' : 'header.nav.collapse',
          )}
          title={t(collapsed ? 'header.nav.expand' : 'header.nav.collapse')}
          onClick={onToggle}>
          <span className="ib-side-label small">
            {t('header.nav.collapse')}
          </span>
          <Icon
            name={
              collapsed
                ? 'layout-sidebar-inset'
                : 'layout-sidebar-inset-reverse'
            }
          />
        </button>
      )}

      {withTip(
        t('header.nav.question'),
        <NavLink
          to="/questions"
          aria-label={t('header.nav.question')}
          className={({ isActive }) =>
            isActive || pathname === '/' ? 'nav-link active' : 'nav-link'
          }>
          <Icon name="question-circle-fill" className={iconClass} />
          <span className="ib-side-label">{t('header.nav.question')}</span>
        </NavLink>,
      )}

      {ai_enabled &&
        withTip(
          t('ai_assistant', { keyPrefix: 'page_title' }),
          <NavLink
            to="/ai-assistant"
            aria-label={t('ai_assistant', { keyPrefix: 'page_title' })}
            className={() =>
              pathname === '/ai-assistant' ? 'nav-link active' : 'nav-link'
            }>
            <Icon name="chat-square-text-fill" className={iconClass} />
            <span className="ib-side-label">
              {t('ai_assistant', { keyPrefix: 'page_title' })}
            </span>
          </NavLink>,
        )}

      {withTip(
        t('header.nav.tag'),
        <NavLink
          to="/tags"
          aria-label={t('header.nav.tag')}
          className={() =>
            pathname === '/tags' ? 'nav-link active' : 'nav-link'
          }>
          <Icon name="tags-fill" className={iconClass} />
          <span className="ib-side-label">{t('header.nav.tag')}</span>
        </NavLink>,
      )}

      {withTip(
        t('header.nav.user'),
        <NavLink
          to="/users"
          className="nav-link"
          aria-label={t('header.nav.user')}>
          <Icon name="people-fill" className={iconClass} />
          <span className="ib-side-label">{t('header.nav.user')}</span>
        </NavLink>,
      )}

      {withTip(
        t('header.nav.badges'),
        <NavLink
          to="/badges"
          className="nav-link"
          aria-label={t('header.nav.badges')}>
          <Icon name="award-fill" className={iconClass} />
          <span className="ib-side-label">{t('header.nav.badges')}</span>
        </NavLink>,
      )}

      {!collapsed && (
        <PluginRender
          slug_name="quick_links"
          type={PluginType.Sidebar}
          request={request}
          navigate={navigate}
        />
      )}

      {can_revision || userInfo?.role_id === 2 ? (
        <>
          {collapsed ? (
            <hr className="my-2" />
          ) : (
            <div className="py-2 px-3 mt-3 small fw-bold">
              {t('header.nav.moderation')}
            </div>
          )}
          {can_revision &&
            withTip(
              `${t('header.nav.review')}${reviewCount ? ` (${reviewCount})` : ''}`,
              <NavLink
                to="/review"
                className="nav-link"
                aria-label={t('header.nav.review')}>
                <Icon name="shield-fill-check" className={iconClass} />
                <span className="ib-side-label">{t('header.nav.review')}</span>
                <span className="float-end ib-side-label">{reviewCount}</span>
              </NavLink>,
            )}

          {userInfo?.role_id === 2
            ? withTip(
                t('header.nav.admin'),
                <NavLink
                  to="/admin"
                  className="nav-link"
                  aria-label={t('header.nav.admin')}>
                  <Icon name="gear-fill" className={iconClass} />
                  <span className="ib-side-label">{t('header.nav.admin')}</span>
                </NavLink>,
              )
            : null}
        </>
      ) : null}
    </Nav>
  );
};

export default Index;
