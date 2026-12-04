// The files being edited with changes not saved, by editor (the preview
// panel's, and the snippets dialog's over it): only their names, never their
// text. What would close an editor asks first; so does leaving the page.

const unsaved = new Map<symbol, string>();

const onUnload = (e: BeforeUnloadEvent) => {
  e.preventDefault();
  // Older browsers want a return value to ask.
  e.returnValue = "";
};

// Marks (a name) or clears (null) one editor's unsaved changes; another
// editor's mark stays.
export function markUnsaved(editor: symbol, name: string | null) {
  const before = unsaved.size > 0;
  if (name) unsaved.set(editor, name);
  else unsaved.delete(editor);
  const after = unsaved.size > 0;
  if (after && !before) window.addEventListener("beforeunload", onUnload);
  if (before && !after) window.removeEventListener("beforeunload", onUnload);
}

// Whether what would close the editor (or, without one, any editor) may go
// ahead: nothing unsaved there, or the changes are to be discarded.
export function mayLeave(editor?: symbol): boolean {
  const names = editor
    ? unsaved.has(editor)
      ? [unsaved.get(editor)!]
      : []
    : [...unsaved.values()];
  if (!names.length) return true;
  if (!confirm(`Discard your unsaved changes to ${names.join(", ")}?`))
    return false;
  if (editor) markUnsaved(editor, null);
  else for (const k of [...unsaved.keys()]) markUnsaved(k, null);
  return true;
}
