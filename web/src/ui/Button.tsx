import { Button as SillarButton, IconButton as SillarIconButton } from '@sillarui/react';
import type { ComponentProps, ReactNode } from 'react';
import { ask, type Question } from '../lib/feedback';
import { cx } from './cx';

type Look = { variant?: 'primary' | 'outline' | 'ghost' | 'danger'; small?: boolean };
type ButtonProps = Omit<ComponentProps<typeof SillarButton>, 'variant' | 'size'> & Look;

export function Button({ variant = 'primary', small, ...rest }: ButtonProps) {
  return <SillarButton variant={variant === 'primary' ? 'solid' : variant} size={small ? 'sm' : 'md'} {...rest} />;
}

type IconProps = Omit<ComponentProps<typeof SillarIconButton>, 'label'> & { label: string; danger?: boolean; children: ReactNode };

export function IconButton({ danger, className, ...rest }: IconProps) {
  return <SillarIconButton className={cx(danger && 'is-danger', className)} {...rest} />;
}

const confirmed = async (question: Question, run: () => void) => (await ask(question)) && run();

type Confirm = { question: Question; onConfirm: () => void };

/** Botón que pregunta antes de hacer algo que no tiene vuelta atrás. */
export function ConfirmButton({ question, onConfirm, ...rest }: ButtonProps & Confirm) {
  return <Button onClick={() => confirmed(question, onConfirm)} {...rest} />;
}

export function ConfirmIconButton({ question, onConfirm, ...rest }: IconProps & Confirm) {
  return <IconButton danger onClick={() => confirmed(question, onConfirm)} {...rest} />;
}
