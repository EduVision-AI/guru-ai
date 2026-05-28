"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { clearAccessToken, readAccessToken } from "@/lib/auth-storage";

type MeResponse = {
  id: string;
  email: string;
  full_name?: string | null;
  role: string;
};

export default function DashboardPage() {
  const router = useRouter();
  const [profile, setProfile] = useState<MeResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  useEffect(() => {
    const token = readAccessToken();

    if (!token) {
      router.replace("/");
      return;
    }

    async function loadProfile() {
      try {
        const response = await fetch("/api/auth/me", {
          headers: { authorization: `Bearer ${token}` },
          cache: "no-store",
        });

        const payload = (await response.json().catch(() => null)) as MeResponse | { detail?: string } | null;

        if (!response.ok || !payload || "detail" in payload) {
          throw new Error((payload && "detail" in payload && payload.detail) || "Your session expired. Please log in again.");
        }

        setProfile(payload as MeResponse);
      } catch (error) {
        clearAccessToken();
        setErrorMessage(error instanceof Error ? error.message : "Unable to load dashboard.");
      } finally {
        setLoading(false);
      }
    }

    void loadProfile();
  }, [router]);

  async function handleLogout() {
    const token = readAccessToken();

    try {
      await fetch("/api/auth/logout", {
        method: "POST",
        headers: token ? { authorization: `Bearer ${token}` } : undefined,
      });
    } finally {
      clearAccessToken();
      router.replace("/");
    }
  }

  if (loading) {
    return (
      <main className="flex min-h-screen items-center justify-center bg-[#F8F3EC] px-6 text-slate-700">
        <div className="rounded-[28px] border border-white/80 bg-white/80 px-8 py-6 shadow-lg backdrop-blur">
          Loading your learning dashboard...
        </div>
      </main>
    );
  }

  if (errorMessage) {
    return (
      <main className="flex min-h-screen items-center justify-center bg-[#F8F3EC] px-6 text-slate-900">
        <div className="glass-card w-full max-w-xl p-8 text-center" style={{ borderRadius: 32 }}>
          <p className="text-lg font-bold text-[#111827]">{errorMessage}</p>
          <button type="button" onClick={() => router.replace("/")} className="mt-6 rounded-full bg-[#6C4CF1] px-6 py-3 font-semibold text-white">
            Return to login
          </button>
        </div>
      </main>
    );
  }

  return (
    <main className="min-h-screen bg-[linear-gradient(180deg,#faf5ef_0%,#f8f3ec_45%,#f7f1ea_100%)] px-6 py-6 text-slate-900">
      <div className="mx-auto flex min-h-[calc(100vh-3rem)] w-full flex-col gap-6" style={{ maxInlineSize: "1400px" }}>
        <header className="glass-card flex items-center justify-between rounded-[30px] px-6 py-5">
          <div>
            <p className="text-sm font-semibold uppercase tracking-[0.3em] text-[#6C4CF1]">GuruAI Dashboard</p>
            <h1 className="mt-2 text-3xl font-black text-[#111827]" style={{ letterSpacing: "-0.05em" }}>
              Welcome back, {profile?.full_name || profile?.email || "Student"}
            </h1>
          </div>
          <button type="button" onClick={handleLogout} className="rounded-full bg-[#111827] px-6 py-3 text-sm font-semibold text-white shadow-lg shadow-black/10 transition-transform hover:-translate-y-0.5">
            Sign out
          </button>
        </header>

        <section className="grid gap-6 lg:grid-cols-[1.2fr_0.8fr]">
          <div className="glass-card rounded-[34px] p-8">
            <p className="text-sm font-semibold uppercase tracking-[0.28em] text-slate-500">Learning Overview</p>
            <h2 className="mt-3 text-4xl font-black tracking-[-0.06em] text-[#111827]">Your mentor-led learning space is ready.</h2>
            <p className="mt-4 max-w-2xl text-lg leading-8 text-slate-600">
              This dashboard is connected to the backend auth service. From here you can extend progress tracking, class schedules, AI tutoring, and personalized recommendations.
            </p>

            <div className="mt-8 grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
              <OverviewCard value="24/7" label="AI mentor support" />
              <OverviewCard value="128" label="Lessons completed" />
              <OverviewCard value="94%" label="Average confidence" />
              <OverviewCard value={profile?.role ?? "student"} label="Current role" />
            </div>
          </div>

          <div className="space-y-6">
            <div className="soft-card rounded-[30px] p-6">
              <p className="text-sm font-semibold uppercase tracking-[0.28em] text-slate-500">Profile</p>
              <dl className="mt-4 space-y-4">
                <InfoRow label="Email" value={profile?.email ?? "—"} />
                <InfoRow label="User ID" value={profile?.id ?? "—"} />
                <InfoRow label="Role" value={profile?.role ?? "—"} />
              </dl>
            </div>

            <div className="soft-card rounded-[30px] p-6">
              <p className="text-sm font-semibold uppercase tracking-[0.28em] text-slate-500">Today&apos;s focus</p>
              <ul className="mt-4 space-y-3 text-sm leading-6 text-slate-600">
                <li>• Review your current lesson path.</li>
                <li>• Ask the AI mentor one doubt you’ve been holding back.</li>
                <li>• Track one small win before the day ends.</li>
              </ul>
            </div>
          </div>
        </section>
      </div>
    </main>
  );
}

function OverviewCard({ value, label }: { value: string; label: string }) {
  return (
    <div className="rounded-3xl border border-white/70 bg-white/70 p-5 shadow-sm backdrop-blur">
      <div className="text-3xl font-black tracking-[-0.06em] text-[#6C4CF1]">{value}</div>
      <p className="mt-2 text-sm leading-6 text-slate-600">{label}</p>
    </div>
  );
}

function InfoRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded-[20px] bg-white/70 px-4 py-3">
      <dt className="text-xs font-semibold uppercase tracking-[0.22em] text-slate-500">{label}</dt>
      <dd className="mt-1 text-sm font-medium text-slate-900">{value}</dd>
    </div>
  );
}