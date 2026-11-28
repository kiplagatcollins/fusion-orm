'use client';

import { useEffect } from 'react';

/**
 * Marks dialect tab triggers (SQLite / PostgreSQL) with data-dialect-chip so
 * global.css can render the semantic dialect dots. The remark-code-tab
 * plugin emits direct component references that bypass mdx-components, so
 * CSS alone cannot identify these tab groups.
 */
export function DialectChips() {
  useEffect(() => {
    const mark = () => {
      document
        .querySelectorAll('[role="tablist"] button[role="tab"]')
        .forEach((b) => {
          const text = b.textContent?.trim();
          if (text === 'SQLite' || text === 'PostgreSQL') {
            b.setAttribute('data-dialect-chip', text);
          }
        });
    };
    mark();
    const mo = new MutationObserver(mark);
    mo.observe(document.body, { childList: true, subtree: true });
    return () => mo.disconnect();
  }, []);
  return null;
}
