import { useRef, useState, type DragEvent } from 'react';
import { toastError } from '../../lib/feedback';
import { readDrop } from '../../lib/uploads';

/** Arrastrar y soltar archivos sobre una zona. `enabled` la activa. */
export function useDropZone(enabled: boolean, onFiles: (files: { path: string; file: File }[]) => unknown) {
  const [dragging, setDragging] = useState(false);
  const depth = useRef(0); // entrar y salir de un hijo también dispara eventos
  if (!enabled) return { dragging: false, handlers: {} };
  const handlers = {
    onDragEnter: (e: DragEvent) => {
      if (!e.dataTransfer.types.includes('Files')) return;
      e.preventDefault();
      depth.current++;
      setDragging(true);
    },
    onDragOver: (e: DragEvent) => e.preventDefault(),
    onDragLeave: () => {
      depth.current = Math.max(0, depth.current - 1);
      if (depth.current === 0) setDragging(false);
    },
    onDrop: (e: DragEvent) => {
      e.preventDefault();
      depth.current = 0;
      setDragging(false);
      readDrop(e.dataTransfer).then(onFiles).catch(toastError);
    },
  };
  return { dragging, handlers };
}
