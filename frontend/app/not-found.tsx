import Link from "next/link";
export default function NotFound() {
  return (
    <div className="card mx-auto max-w-md space-y-3 text-center">
      <h1 className="text-2xl font-extrabold">Halaman tidak ditemukan</h1>
      <Link href="/" className="btn-primary">Ke katalog</Link>
    </div>
  );
}
