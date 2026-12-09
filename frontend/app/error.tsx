"use client";
export default function ErrorPage({ reset }: { error: Error; reset: () => void }) {
  return (
    <div role="alert" className="card mx-auto max-w-md space-y-3 text-center">
      <h1 className="text-2xl font-extrabold">Terjadi kesalahan</h1>
      <p className="text-stone-600">Halaman gagal dimuat. Server mungkin sedang bangun, coba lagi sebentar.</p>
      <button className="btn-primary" onClick={reset}>Coba lagi</button>
    </div>
  );
}
