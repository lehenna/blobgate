import { FolderPlus, FolderUp, Upload } from 'lucide-react';
import { useRef, useState } from 'react';
import { Button, Field, Modal, ModalForm } from '../../ui';

/** Botones para crear una carpeta y elegir archivos o carpetas. */
export function UploadActions({ onFiles, onFolder }: { onFiles: (files: { path: string; file: File }[]) => unknown; onFolder: (name: string) => void }) {
  const [naming, setNaming] = useState(false);
  const filesInput = useRef<HTMLInputElement>(null);
  const folderInput = useRef<HTMLInputElement>(null);
  const pick = (input: HTMLInputElement) => {
    void onFiles([...(input.files ?? [])].map((file) => ({ path: file.webkitRelativePath || file.name, file })));
    input.value = '';
  };
  return (
    <div className="flex flex-wrap gap-2">
      <Button variant="outline" small onClick={() => setNaming(true)}><FolderPlus className="size-4" /> New folder</Button>
      <Button variant="outline" small onClick={() => folderInput.current?.click()}><FolderUp className="size-4" /> Upload folder</Button>
      <Button small onClick={() => filesInput.current?.click()}><Upload className="size-4" /> Upload files</Button>
      <input ref={filesInput} type="file" multiple hidden onChange={(e) => pick(e.currentTarget)} />
      <input ref={(el) => { folderInput.current = el; el?.setAttribute('webkitdirectory', ''); }} type="file" hidden onChange={(e) => pick(e.currentTarget)} />
      {naming && (
        <Modal title="New folder" onClose={() => setNaming(false)}>
          <ModalForm
            action="Open folder"
            busy={false}
            error={null}
            onClose={() => setNaming(false)}
            onSubmit={(d) => {
              setNaming(false);
              onFolder(String(d.get('name')).trim());
            }}
          >
            <Field label="Name" name="name" required autoFocus pattern="\s*(?!\.{1,2}\s*$)[^\/\\]*[^\/\\\s][^\/\\]*" hint="It will be saved when you upload the first file." />
          </ModalForm>
        </Modal>
      )}
    </div>
  );
}
