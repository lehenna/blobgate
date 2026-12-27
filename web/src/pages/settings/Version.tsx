import { RefreshCw } from 'lucide-react';
import { api } from '../../lib/api';
import { useAction } from '../../lib/useAction';
import { Button, CodeBox, Section, SettingRow } from '../../ui';

const UPDATE = 'sh /opt/blobgate/install.sh';

export function Version({ current }: { current: string }) {
  const check = useAction({ run: () => api.get<{ latest: string }>('/system/latest') });
  return (
    <Section title="Version">
      <SettingRow title={`Blobgate ${current}`} text={status(current, check.data?.latest)}>
        <Button variant="outline" small busy={check.isPending} onClick={() => check.mutate()}>
          <RefreshCw className="size-4" /> Check for updates
        </Button>
      </SettingRow>
      {check.data && check.data.latest !== current && (
        <div className="grid gap-2 border-t border-ink-200 p-5 text-sm dark:border-ink-800">
          <p>
            To update, run this on the server and choose <b>Update</b>. If you are not root, the folder is <code className="font-mono">~/blobgate</code>.
          </p>
          <CodeBox text={UPDATE} label="Copy the command" />
        </div>
      )}
    </Section>
  );
}

function status(current: string, latest?: string) {
  if (!latest) return 'Checking asks GitHub for the latest release.';
  if (latest === current) return 'You have the latest version.';
  return `Version ${latest} is available.`;
}
