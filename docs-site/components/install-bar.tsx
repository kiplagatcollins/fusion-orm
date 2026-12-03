'use client';

import { useState } from 'react';
import { Check, Copy } from 'lucide-react';

const INSTALL = 'go get github.com/kiplagatcollins/fusion-orm';

/**
 * InstallBar — the copyable `go get` command. Feedback is label + icon, not
 * color alone, and it resets after 1.6s.
 */
export function InstallBar() {
  const [copied, setCopied] = useState(false);

  async function copy() {
    try {
      await navigator.clipboard?.writeText(INSTALL);
    } catch {
      // Clipboard permission denied — the command is still selectable.
    }
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1600);
  }

  return (
    <div className="inline-flex items-center gap-3 rounded-md border border-(--color-outline-variant) bg-(--color-surface-container-lowest) py-2 pr-2 pl-4 shadow-sm">
      <code className="font-mono text-code-md text-(--color-on-surface) select-all">
        {INSTALL}
      </code>
      <button
        type="button"
        onClick={copy}
        aria-label="Copy install command"
        className="inline-flex items-center gap-1.5 rounded-sm bg-(--color-surface-container-low) px-2.5 py-1.5 font-sans text-label-sm text-(--color-on-surface-variant) transition-colors duration-[120ms] ease-out hover:bg-(--color-surface-container) hover:text-(--color-on-surface) focus-visible:outline-none dark:bg-(--color-surface-container) dark:hover:bg-(--color-surface-container-high)"
      >
        {copied ? (
          <Check aria-hidden="true" className="size-4" />
        ) : (
          <Copy aria-hidden="true" className="size-4" />
        )}
        <span aria-live="polite">{copied ? 'Copied' : 'Copy'}</span>
      </button>
    </div>
  );
}
