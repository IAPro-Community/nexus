/**
 * i18n key for the well-known places the host reports by icon. Drives and
 * other folders return null: their labels are volume names or paths from the
 * host and are shown as-is.
 */
export function bookmarkLabelKey(icon: string): string | null {
  switch (icon) {
    case 'home':
      return 'projectManager.placeHome';
    case 'desktop':
      return 'projectManager.placeDesktop';
    case 'documents':
      return 'projectManager.placeDocuments';
    case 'root':
      return 'projectManager.placeRoot';
    default:
      return null;
  }
}
