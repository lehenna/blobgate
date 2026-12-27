import { Copy } from 'lucide-react';
import { copy } from '../lib/feedback';
import { IconButton } from './Button';

export function CodeBox({ text, label }: { text: string; label: string }) {
  return (
    <div className="code-box">
      <pre className="min-w-0 flex-1 overflow-x-auto py-2 font-mono text-xs leading-relaxed">{text}</pre>
      <IconButton label={label} onClick={() => copy(text)}>
        <Copy className="size-4" />
      </IconButton>
    </div>
  );
}
