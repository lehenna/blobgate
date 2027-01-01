import { Copy } from 'lucide-react';
import { copy } from '../lib/feedback';
import { IconButton } from './Button';

export function CodeBox({ text, label }: { text: string; label: string }) {
  return (
    <div className="code-box">
      <pre className="code-box__text">{text}</pre>
      <IconButton label={label} onClick={() => copy(text)}>
        <Copy className="icon" />
      </IconButton>
    </div>
  );
}
