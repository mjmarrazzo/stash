export async function copyText(value: string): Promise<void> {
  // navigator.clipboard only exists in secure contexts, and Stash is often served over plain HTTP.
  if (navigator.clipboard) {
    try {
      return await navigator.clipboard.writeText(value);
    } catch {
      // fall through to the legacy copy
    }
  }

  const field = document.createElement('textarea');
  field.value = value;
  field.readOnly = true;
  field.style.position = 'fixed';
  field.style.opacity = '0';
  const focused = document.activeElement as HTMLElement | null;
  // A modal dialog makes everything outside it unselectable.
  (document.querySelector('dialog[open]') ?? document.body).append(field);
  try {
    field.select();
    if (!document.execCommand('copy')) throw new Error('copy rejected');
  } finally {
    field.remove();
    focused?.focus();
  }
}
