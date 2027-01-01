import gate from './gate.svg?raw';

export const logo = `${import.meta.env.BASE_URL}favicon.svg`;

/** Concentric arches: Blobgate's gate. The layers add up and lighten the threshold. */
export function Arches({ at }: { at: 'corner' | 'center' }) {
  const radii = Array.from({ length: 9 }, (_, i) => 960 - i * 86);
  return (
    <div aria-hidden className="arches">
      <svg viewBox="0 0 2000 2000" className={`arches__art arches__art--${at}`}>
        {radii.map((r) => (
          <path
            key={r}
            d={`M${1000 - r} 2000V940a${r} ${r} 0 0 1 ${2 * r} 0V2000`}
            fillOpacity={0.022}
            strokeOpacity={0.13}
          />
        ))}
      </svg>
    </div>
  );
}

/** How many door colors the styles define. */
const DOORS = 7;

/** An app's door. The color comes from its identifier, so it never changes. */
export function Door({ slug, name }: { slug: string; name: string }) {
  let hash = 2166136261; // FNV-1a
  for (const c of slug) hash = Math.imul(hash ^ c.charCodeAt(0), 16777619) >>> 0;
  return (
    <span
      aria-hidden
      className={`door door--${hash % DOORS}`}
    >
      {[...name.trim()][0]?.toUpperCase()}
    </span>
  );
}

/** The gate with its guardian. Decoration only: the website uses the same drawing. */
export const GateArt = () => <div dangerouslySetInnerHTML={{ __html: gate }} />;
