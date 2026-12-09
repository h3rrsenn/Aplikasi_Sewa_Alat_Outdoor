/** SewaGear logo (icon + name), shown above the login and register forms. */
export default function Brand() {
  return (
    // Dark green panel so the original navbar colours (white "Sewa", amber "Gear") stay readable.
    <div className="flex flex-col items-center gap-1 rounded-2xl bg-forest-900 px-6 py-5 text-center">
      <span aria-hidden="true" className="text-4xl">⛺</span>
      <p className="text-3xl font-extrabold tracking-tight text-white">Sewa<span className="text-[#FFD230]">Gear</span></p>
      <p className="text-sm text-forest-100">Sewa alat outdoor, tanpa ribet.</p>
    </div>
  );
}
