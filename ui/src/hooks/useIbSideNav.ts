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

import { useState } from 'react';

// ib: sol menünün dar/geniş durumu; tarayıcıda saklanır, sayfalar arasında korunur.
const KEY = '_ib_side_nav_collapsed_';

const read = () => {
  try {
    return window.localStorage.getItem(KEY) === '1';
  } catch {
    return false;
  }
};

export default function useIbSideNav() {
  const [collapsed, setCollapsed] = useState(read);
  const toggle = () => {
    setCollapsed((prev) => {
      try {
        window.localStorage.setItem(KEY, prev ? '0' : '1');
      } catch {
        // saklanamazsa yalnız bu sayfa için geçerli olur
      }
      return !prev;
    });
  };
  return { collapsed, toggle };
}
