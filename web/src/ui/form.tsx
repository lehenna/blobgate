import { ChoiceCards, SearchInput as SillarSearchInput, Segmented } from '@sillarui/react';
import { useId, type FormEvent } from 'react';

export { Checkbox, Field, NumberStepper, PasswordInput, Select, Switch } from '@sillarui/react';

export type Option = { value: string; label: string; text?: string; icon?: string };

type ChoiceProps = { label: string; options: Option[]; value: string; name?: string; onChange?: (value: string) => void };

/** Elegir entre pocas opciones a la vista: tarjetas si necesitan explicación, segmentos si no. */
function choice(Component: typeof ChoiceCards) {
  return function Choice({ label, options, value, name, onChange }: ChoiceProps) {
    const id = useId();
    const change = (e: FormEvent<HTMLElement>) => onChange?.((e.target as HTMLInputElement).value);
    return <Component legend={label} name={name ?? id} options={options} value={value} onChange={change} />;
  };
}

export const Cards = choice(ChoiceCards);
export const Segments = choice(Segmented);

export function SearchInput({ label, value, onChange }: { label: string; value: string; onChange: (value: string) => void }) {
  return <SillarSearchInput className="sr-label mb-5 max-w-sm" label={label} placeholder={label} value={value} onChange={(e) => onChange((e.target as HTMLInputElement).value)} />;
}
