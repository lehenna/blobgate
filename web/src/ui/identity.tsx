import gate from './gate.svg?raw';

export const logo = `${import.meta.env.BASE_URL}favicon.svg`;

/** Arcos concéntricos: la puerta de Blobgate. Las capas se suman y aclaran el umbral. */
export function Arches({ className }: { className: string }) {
  const radii = Array.from({ length: 9 }, (_, i) => 960 - i * 86);
  return (
    <div aria-hidden className="pointer-events-none fixed inset-0 -z-10 overflow-hidden">
      <svg viewBox="0 0 2000 2000" className={`absolute size-[2000px] max-w-none text-brand dark:text-brand-soft ${className}`}>
        {radii.map((r) => (
          <path
            key={r}
            d={`M${1000 - r} 2000V940a${r} ${r} 0 0 1 ${2 * r} 0V2000`}
            className="fill-current stroke-current"
            fillOpacity={0.022}
            strokeOpacity={0.13}
          />
        ))}
      </svg>
    </div>
  );
}

const doors = [
  'bg-brand text-white',
  'bg-glow text-ink-950',
  'bg-[#d9573f] text-white',
  'bg-[#3c6fb0] text-white',
  'bg-[#84527f] text-white',
  'bg-[#5f7d2e] text-white',
  'bg-[#2b4a53] text-white',
];

/** Puerta de una app. El color sale de su identificador, así que no cambia nunca. */
export function Door({ slug, name }: { slug: string; name: string }) {
  let hash = 2166136261; // FNV-1a
  for (const c of slug) hash = Math.imul(hash ^ c.charCodeAt(0), 16777619) >>> 0;
  return (
    <span
      aria-hidden
      className={`flex h-12 w-10 shrink-0 items-end justify-center rounded-t-[20px] rounded-b-md pb-2 font-display text-xl leading-none font-extrabold ${doors[hash % doors.length]}`}
    >
      {[...name.trim()][0]?.toUpperCase()}
    </span>
  );
}

/** La puerta con su guardián. Solo decora: el dibujo es el mismo que usa la web. */
export const GateArt = () => <div dangerouslySetInnerHTML={{ __html: gate }} />;
