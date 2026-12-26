import { BookOpenText, FileText, Film, Image, Music, Shapes, type LucideIcon } from 'lucide-react';
import type { OutputKind } from './outputsApi';

export const kindIcons: Record<OutputKind, LucideIcon> = {
  image: Image,
  document: BookOpenText,
  text: FileText,
  video: Film,
  audio: Music,
  download: Shapes,
};
