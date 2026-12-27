import { File as FileIcon, FileText, Image } from 'lucide-react';
import type { FileObject } from '../../lib/types';

const images = /\.(png|jpe?g|gif|webp|avif|svg|ico|bmp)$/i;
const texts = /\.(txt|md|json|csv|log|xml|ya?ml|html?|css|js|ts|sql|ini|conf|toml)$/i;

export const isImage = (name: string) => images.test(name);
export const canPreview = (f: FileObject) => (images.test(f.path) && f.size <= 25 << 20) || (texts.test(f.path) && f.size <= 1 << 20);

export function iconFor(name: string) {
  if (images.test(name)) return Image;
  if (texts.test(name)) return FileText;
  return FileIcon;
}
