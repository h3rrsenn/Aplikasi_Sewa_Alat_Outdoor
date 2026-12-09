import { gearImageUrl, hasGearImage } from "@/lib/gearImage";
import type { Gear } from "@/lib/types";

/**
 * Photo of a gear, or the tent placeholder when it has none. Works in server and client components.
 * Pass `decorative` where the gear name is already shown next to it (e.g. table rows).
 */
export default function GearImage({ gear, className = "", placeholderClass = "text-5xl", decorative = false }: {
  gear: Pick<Gear, "id" | "name" | "image_version">; className?: string; placeholderClass?: string; decorative?: boolean;
}) {
  if (hasGearImage(gear)) {
    // eslint-disable-next-line @next/next/no-img-element
    return <img src={gearImageUrl(gear)} alt={decorative ? "" : gear.name} loading="lazy" className={`object-cover ${className}`} />;
  }
  const a11y = decorative ? { "aria-hidden": true as const } : { role: "img", "aria-label": `${gear.name} (belum ada foto)` };
  return <div {...a11y} className={`grid place-items-center bg-forest-50 ${placeholderClass} ${className}`}>⛺</div>;
}
