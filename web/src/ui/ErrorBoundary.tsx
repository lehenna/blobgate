import { TriangleAlert } from 'lucide-react';
import { Component, type ReactNode } from 'react';
import { Button } from './Button';
import { Empty } from './states';

/** Evita la página en blanco si falla una pantalla o falta un archivo tras actualizar Blobgate. */
export class ErrorBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  render() {
    if (!this.state.failed) return this.props.children;
    return (
      <Empty icon={<TriangleAlert />} title="This screen has failed">
        <p>Reload the page. If it happens again, check the browser console.</p>
        <Button small onClick={() => location.reload()}>Reload</Button>
      </Empty>
    );
  }
}
