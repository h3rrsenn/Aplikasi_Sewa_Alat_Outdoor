/** Gear photo helpers. One photo per gear, stored by the API (see GET /gears/{id}/image). */
export const hasGearImage = (g: { image_version: number }) => g.image_version > 0;

/** Public URL of a gear's photo; ?v=<image_version> makes the browser reload it after a new upload. */
export const gearImageUrl = (g: { id: number; image_version: number }) => `/api/v1/gears/${g.id}/image?v=${g.image_version}`;
