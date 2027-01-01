import { TriangleAlert } from 'lucide-react';
import { Component, type ReactNode } from 'react';
import { Button } from './Button';
import { t } from './i18n';
import { Empty } from './states';

/** Avoids a blank page if a screen fails or a file is missing after updating Blobgate. */
export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  render() {
    if (!this.state.failed) return this.props.children;
    return (
      <Empty icon={<TriangleAlert />} title={t('This screen has failed')}>
        <p>{t('Reload the page. If it happens again, check the browser console.')}</p>
        <Button small onClick={() => location.reload()}>{t('Reload')}</Button>
      </Empty>
    );
  }
}
