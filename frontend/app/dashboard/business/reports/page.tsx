"use client";

import { ArrowLeft, BarChart2 } from "lucide-react";
import Link from "next/link";

export default function BusinessReportsPage() {
  return (
    <div className="min-h-screen bg-cream">
      <div className="max-w-2xl mx-auto px-4 py-10">
        <Link
          href="/dashboard/business"
          className="inline-flex items-center gap-2 text-sm text-gray-500 hover:text-teal mb-8 transition-colors"
        >
          <ArrowLeft size={16} />
          Kembali ke Dashboard
        </Link>

        <div className="bg-white rounded-2xl shadow-warm p-10 text-center">
          <div className="w-16 h-16 rounded-2xl bg-teal-light flex items-center justify-center mx-auto mb-5">
            <BarChart2 size={28} className="text-teal" />
          </div>
          <h1 className="text-xl font-bold text-gray-800 mb-2">Laporan & Analitik</h1>
          <p className="text-sm text-gray-500">
            Fitur ini sedang dalam pengembangan. Segera hadir!
          </p>
        </div>
      </div>
    </div>
  );
}
