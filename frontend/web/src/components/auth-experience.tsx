"use client";

import { useEffect, useState, type FormEvent, type ReactNode } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { clearAccessToken, readAccessToken, storeAccessToken } from "@/lib/auth-storage";

type AuthMode = "login" | "register";

function Icon({ children }: { children: ReactNode }) {
  return (
    <span className="flex h-12 w-12 items-center justify-center rounded-2xl bg-[#EEE7FF] text-[#6C4CF1]">
      {children}
    </span>
  );
}

function Sparkle() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" className="h-5 w-5">
      <path d="M12 2l1.85 5.65L19.5 9.5l-5.65 1.85L12 17l-1.85-5.65L4.5 9.5l5.65-1.85L12 2z" fill="currentColor" />
    </svg>
  );
}

function Shield() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" className="h-5 w-5">
      <path d="M12 2l8 3v6c0 5.25-3.5 9.75-8 11-4.5-1.25-8-5.75-8-11V5l8-3z" fill="currentColor" />
    </svg>
  );
}

export function AuthExperience({ mode, returnHref }: { mode: AuthMode; returnHref: string }) {
  const router = useRouter();
  const [identifier, setIdentifier] = useState("");
  const [fullName, setFullName] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [remember, setRemember] = useState(true);
  const [isLoading, setIsLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  useEffect(() => {
    if (readAccessToken()) {
      router.replace("/dashboard");
    }
  }, [router]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setIsLoading(true);
    setErrorMessage(null);

    try {
      if (mode === "register" && password !== confirmPassword) {
        throw new Error("Passwords do not match.");
      }

      const endpoint = mode === "login" ? "/api/auth/login" : "/api/auth/register";
      const body =
        mode === "login"
          ? new URLSearchParams({ username: identifier, password }).toString()
          : JSON.stringify({ email: identifier, password, full_name: fullName || undefined });

      const response = await fetch(endpoint, {
        method: "POST",
        headers:
          mode === "login"
            ? { "content-type": "application/x-www-form-urlencoded" }
            : { "content-type": "application/json" },
        body,
      });

      const payload = (await response.json().catch(() => null)) as { access_token?: string; detail?: string } | null;

      if (!response.ok || !payload?.access_token) {
        throw new Error(payload?.detail ?? "Unable to complete authentication right now.");
      }

      storeAccessToken(payload.access_token, remember);
      router.push("/dashboard");
      router.refresh();
    } catch (error) {
      clearAccessToken();
      setErrorMessage(error instanceof Error ? error.message : "Authentication failed.");
    } finally {
      setIsLoading(false);
    }
  }

  const heading = mode === "login" ? "Login to" : "Create your";
  const title = mode === "login" ? "GuruAI" : "GuruAI account";
  const subtitle = mode === "login" ? "Continue your learning journey." : "Start your personal learning space in a few seconds.";

  return (
    <main className="guruai-shell min-h-screen overflow-hidden text-slate-900">
      <div className="guruai-grid min-h-screen">
        <div className="mx-auto flex min-h-screen w-full max-w-400 flex-col px-6 py-6 lg:px-8">
          <header className="mb-8 flex items-center justify-between">
            <Link href="/" className="flex items-center gap-3">
              <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-[#111827] text-white shadow-lg shadow-[#6C4CF1]/20">
                <span className="text-xl">🎓</span>
              </div>
              <div>
                <div className="text-[1.9rem] font-extrabold tracking-tight text-[#111827]">
                  Guru<span className="text-[#6C4CF1]">AI</span>
                </div>
                <p className="text-xs font-medium uppercase tracking-[0.28em] text-slate-500">Personal Learning Mentor</p>
              </div>
            </Link>

            <Link
              href={returnHref}
              className="hidden rounded-full border border-white/60 bg-white/70 px-5 py-3 text-sm font-semibold text-[#6C4CF1] shadow-sm backdrop-blur md:inline-flex"
            >
              {mode === "login" ? "Need an account? Register Free →" : "Already have an account? Login →"}
            </Link>
          </header>

          <div className="grid flex-1 gap-10 lg:grid-cols-[45%_55%] lg:gap-12">
            <section className="flex flex-col justify-between rounded-[36px] px-2 pb-4 lg:px-4 lg:py-2">
              <div className="max-w-155">
                <div className="mb-8 inline-flex items-center gap-2 rounded-full border border-[#D8CCFF] bg-white/70 px-4 py-2 text-sm font-semibold text-[#6C4CF1] shadow-sm backdrop-blur">
                  <Sparkle />
                  Warm AI mentor experience for students
                </div>

                <h1 className="max-w-155 text-[3.2rem] font-black leading-[1.02] tracking-[-0.08em] text-[#111827] sm:text-[4rem] lg:text-[4.75rem]">
                  Welcome Back!
                  <br />
                  Continue Your
                  <br />
                  <span className="text-gradient-purple">Learning Journey</span>
                </h1>

                <p className="mt-6 max-w-135 text-lg leading-8 text-slate-600 sm:text-[1.15rem]">
                  {mode === "login"
                    ? "Login to access your personalized dashboard, track progress, attend classes, and learn smarter with GuruAI."
                    : "Register once and unlock personalized learning, instant guidance, and progress tracking in one calm place."}
                </p>
              </div>

              <div className="mt-10 grid gap-6 xl:grid-cols-[1.05fr_0.95fr]">
                <div className="soft-card relative overflow-hidden rounded-[30px] p-5">
                  <div className="absolute right-4 top-4 flex h-12 w-12 items-center justify-center rounded-2xl bg-[#EEE7FF] text-[#6C4CF1]">
                    <span className="text-2xl">🤖</span>
                  </div>
                  <div className="flex items-start gap-4 pr-12">
                    <Icon><span className="text-2xl">🧑‍🏫</span></Icon>
                    <div>
                      <h2 className="text-lg font-bold text-slate-900">AI Teacher</h2>
                      <p className="mt-1 max-w-55 text-sm leading-6 text-slate-600">
                        Always here to guide you with gentle support, explanations, and feedback.
                      </p>
                    </div>
                  </div>
                </div>

                <div className="soft-card relative overflow-hidden rounded-[30px] p-5">
                  <div className="flex items-start gap-4">
                    <Icon><span className="text-2xl">📈</span></Icon>
                    <div>
                      <h2 className="text-lg font-bold text-slate-900">Track Progress</h2>
                      <p className="mt-1 max-w-55 text-sm leading-6 text-slate-600">
                        See how much you&apos;ve improved with clear milestones and learning insight.
                      </p>
                    </div>
                  </div>
                </div>

                <div className="soft-card relative overflow-hidden rounded-[30px] p-5">
                  <div className="flex items-start gap-4">
                    <Icon><span className="text-2xl">🎯</span></Icon>
                    <div>
                      <h2 className="text-lg font-bold text-slate-900">Achieve Goals</h2>
                      <p className="mt-1 max-w-55 text-sm leading-6 text-slate-600">
                        Study smarter and reach your learning goals with clarity and confidence.
                      </p>
                    </div>
                  </div>
                </div>

                <div className="soft-card relative overflow-hidden rounded-[30px] p-5">
                  <div className="absolute right-4 top-4 float-medium text-[#6C4CF1]"><Sparkle /></div>
                  <div className="flex items-start gap-4 pr-12">
                    <Icon><span className="text-2xl">💡</span></Icon>
                    <div>
                      <h2 className="text-lg font-bold text-slate-900">Real-Time Support</h2>
                      <p className="mt-1 max-w-55 text-sm leading-6 text-slate-600">
                        Get instant guidance and a calm learning experience whenever you need it.
                      </p>
                    </div>
                  </div>
                </div>
              </div>

              <div className="mt-10 overflow-hidden rounded-[36px] border border-white/70 bg-[linear-gradient(180deg,rgba(255,255,255,0.9),rgba(255,248,240,0.88))] p-5 shadow-[0_25px_60px_rgba(108,76,241,0.12)] lg:p-6">
                <div className="grid gap-4 xl:grid-cols-[1.05fr_0.95fr]">
                  <div className="relative min-h-117.5 overflow-hidden rounded-[30px] bg-[radial-gradient(circle_at_20%_20%,rgba(255,236,205,0.95),rgba(255,255,255,0.98)_46%,rgba(238,231,255,0.92)_100%)] p-6">
                    <div className="absolute left-6 top-6 rounded-full bg-white/80 px-4 py-2 text-xs font-semibold text-slate-600 shadow-sm backdrop-blur">
                      Study space + AI mentor
                    </div>
                    <div className="absolute right-6 top-8 float-slow rounded-full border border-dashed border-[#6C4CF1]/40 bg-white/70 px-4 py-2 text-sm font-semibold text-[#6C4CF1] backdrop-blur">
                      AI guidance
                    </div>
                    <div className="absolute left-10 top-32 h-14 w-14 rounded-full bg-[#FFE8CB] shadow-lg shadow-[#6C4CF1]/10" />
                    <div className="absolute right-14 top-28 h-10 w-10 rounded-full bg-[#EEE7FF]" />
                    <div className="absolute bottom-12 left-10 h-32 w-40 rounded-[28px] bg-[#F6E6D4] shadow-[0_18px_45px_rgba(124,92,61,0.18)]" />
                    <div className="absolute bottom-10 left-1/2 h-4 w-56 -translate-x-1/2 rounded-full bg-black/10 blur-md" />
                    <div className="absolute bottom-12 left-6 z-10">
                      <div className="relative h-65 w-62.5">
                        <div className="absolute bottom-0 left-0 h-20 w-62.5 rounded-[28px] bg-[#B66E3B] shadow-[0_18px_48px_rgba(124,92,61,0.22)]" />
                        <div className="absolute bottom-12 left-10 h-8 w-40 rounded-full bg-[#9E5F30]" />
                        <div className="absolute bottom-16 left-16 h-36 w-26 rounded-[36px] bg-[#1F2937] shadow-[0_8px_18px_rgba(0,0,0,0.18)]" />
                        <div className="absolute bottom-40 left-16 h-24 w-24 rounded-[50%] bg-[#2B1B14]" />
                        <div className="absolute bottom-44 left-20 h-14 w-16 rounded-full bg-[#F0C6A2]" />
                        <div className="absolute bottom-44 left-22 h-4 w-4 rounded-full bg-[#111827]" />
                        <div className="absolute bottom-41 left-28 h-1.5 w-5 rounded-full bg-[#7A4E32]" />
                        <div className="absolute bottom-48 left-12 h-14 w-28 rounded-t-[999px] bg-[#4F46E5]" />
                        <div className="absolute bottom-58 left-12 h-12 w-28 rounded-t-[999px] bg-[#6C4CF1]" />
                        <div className="absolute bottom-54 left-8 h-20 w-8 rounded-full bg-[#6C4CF1] rotate-[-18deg]" />
                        <div className="absolute bottom-54 left-28.75 h-20 w-8 rounded-full bg-[#6C4CF1] rotate-18" />
                        <div className="absolute bottom-10 left-28 h-16 w-32 rounded-[18px] bg-[#F4F1ED] shadow-[0_18px_40px_rgba(0,0,0,0.12)]" />
                        <div className="absolute bottom-18 left-34 h-2 w-18 rounded-full bg-[#6C4CF1]" />
                        <div className="absolute bottom-14 left-36 h-20 w-24 rounded-xl border-4 border-[#111827] bg-[linear-gradient(135deg,#F8F3EC,#EEF2FF)] shadow-lg" />
                        <div className="absolute bottom-16 left-38 h-4 w-16 rounded-full bg-[#6C4CF1]" />
                      </div>
                    </div>
                    <div className="absolute bottom-20 right-8 float-medium rounded-[28px] border border-white/80 bg-white/85 p-4 shadow-xl backdrop-blur">
                      <div className="flex items-center gap-3">
                        <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[#EEE7FF] text-[#6C4CF1]"><span className="text-xl">✨</span></div>
                        <div>
                          <p className="text-sm font-semibold text-slate-900">AI Mentor</p>
                          <p className="text-xs text-slate-500">Explaining concepts gently</p>
                        </div>
                      </div>
                    </div>
                    <div className="absolute bottom-6 right-14 float-slow rounded-[28px] bg-white/90 p-3 shadow-lg backdrop-blur">
                      <div className="flex items-center gap-2 text-sm font-semibold text-[#6C4CF1]">
                        <span>Progress</span>
                        <span className="rounded-full bg-[#EEE7FF] px-3 py-1">94%</span>
                      </div>
                    </div>
                  </div>

                  <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-1">
                    <FeatureCard icon={<span className="text-2xl">🧠</span>} title="Personalized Learning" description="Lessons adapt to each student’s pace, confidence, and goals." />
                    <FeatureCard icon={<span className="text-2xl">💬</span>} title="Real-Time Doubt Solving" description="Ask questions and get immediate guidance without losing focus." />
                    <FeatureCard icon={<span className="text-2xl">📊</span>} title="Progress Tracking" description="See clear learning streaks, achievements, and improvement trends." />
                    <FeatureCard icon={<span className="text-2xl">🪄</span>} title="AI Mentorship" description="A calm, encouraging mentor experience that feels human and trustworthy." />
                  </div>
                </div>
              </div>
            </section>

            <section className="flex items-center justify-center lg:justify-end">
              <div id="login-card" className="glass-card w-full max-w-155 rounded-[36px] px-6 py-8 sm:px-10 sm:py-12 lg:px-12 lg:py-12">
                <div className="relative">
                  <div className="absolute -right-2 -top-4 hidden h-24 w-24 rounded-full border border-dashed border-[#6C4CF1]/30 md:block" />
                  <div className="flex items-start justify-between gap-4">
                    <div>
                      <h2 className="text-[2.4rem] font-black tracking-[-0.06em] text-[#111827] sm:text-[2.8rem]">
                        {heading} <span className="text-gradient-purple">{title}</span>
                      </h2>
                      <p className="mt-2 text-base text-slate-600 sm:text-lg">{subtitle}</p>
                    </div>

                    <div className="float-slow hidden text-[#6C4CF1] md:block">
                      <Sparkle />
                    </div>
                  </div>

                  <form className="mt-8 space-y-5" onSubmit={handleSubmit}>
                    {mode === "register" ? (
                      <label className="block space-y-2">
                        <span className="text-sm font-semibold text-slate-700">Full Name</span>
                        <div className="input-shell flex items-center gap-3 px-5">
                          <span className="text-slate-400">👤</span>
                          <input value={fullName} onChange={(event) => setFullName(event.target.value)} className="w-full border-0 bg-transparent text-[16px] outline-none placeholder:text-slate-400" type="text" placeholder="Enter your full name" autoComplete="name" required />
                        </div>
                      </label>
                    ) : null}

                    <label className="block space-y-2">
                      <span className="text-sm font-semibold text-slate-700">Email or Username</span>
                      <div className="input-shell flex items-center gap-3 px-5">
                        <span className="text-slate-400">✉</span>
                        <input value={identifier} onChange={(event) => setIdentifier(event.target.value)} className="w-full border-0 bg-transparent text-[16px] outline-none placeholder:text-slate-400" type="text" placeholder={mode === "login" ? "Enter your email or username" : "Enter your email"} autoComplete={mode === "login" ? "username" : "email"} required />
                      </div>
                    </label>

                    <label className="block space-y-2">
                      <span className="text-sm font-semibold text-slate-700">Password</span>
                      <div className="input-shell flex items-center gap-3 px-5">
                        <span className="text-slate-400">🔒</span>
                        <input value={password} onChange={(event) => setPassword(event.target.value)} className="w-full border-0 bg-transparent text-[16px] outline-none placeholder:text-slate-400" type="password" placeholder="Enter your password" autoComplete={mode === "login" ? "current-password" : "new-password"} required />
                      </div>
                    </label>

                    {mode === "register" ? (
                      <label className="block space-y-2">
                        <span className="text-sm font-semibold text-slate-700">Confirm Password</span>
                        <div className="input-shell flex items-center gap-3 px-5">
                          <span className="text-slate-400">🔐</span>
                          <input value={confirmPassword} onChange={(event) => setConfirmPassword(event.target.value)} className="w-full border-0 bg-transparent text-[16px] outline-none placeholder:text-slate-400" type="password" placeholder="Re-enter your password" autoComplete="new-password" required />
                        </div>
                      </label>
                    ) : null}

                    <div className="flex items-center justify-between gap-4">
                      <label className="flex cursor-pointer items-center gap-3 text-sm font-semibold text-slate-700">
                        <input type="checkbox" checked={remember} onChange={(event) => setRemember(event.target.checked)} className="h-5 w-5 rounded border-[#D8CCFF] text-[#6C4CF1] focus:ring-[#6C4CF1]" />
                        Remember me
                      </label>
                      {mode === "login" ? <a href="/forgot-password" className="text-sm font-semibold text-[#6C4CF1]">Forgot password?</a> : null}
                    </div>

                    {errorMessage ? (
                      <div className="rounded-[20px] border border-rose-200 bg-rose-50 px-4 py-3 text-sm font-medium text-rose-700">
                        {errorMessage}
                      </div>
                    ) : null}

                    <button
                      type="submit"
                      disabled={isLoading}
                      className="shine flex h-17 w-full items-center justify-center rounded-[20px] bg-[linear-gradient(135deg,#6C4CF1,#8B6BFF)] text-lg font-bold text-white shadow-[0_20px_40px_rgba(108,76,241,0.35)] transition-transform duration-300 hover:-translate-y-0.5 hover:scale-[1.01] disabled:cursor-not-allowed disabled:opacity-70"
                    >
                      {isLoading ? (mode === "login" ? "Logging in..." : "Creating account...") : mode === "login" ? "Login" : "Register"}
                    </button>
                  </form>

                  <div className="my-8 flex items-center gap-4 text-slate-300">
                    <div className="h-px flex-1 bg-linear-to-r from-transparent via-slate-200 to-transparent" />
                    <span className="text-sm font-medium text-slate-500">or continue with</span>
                    <div className="h-px flex-1 bg-linear-to-r from-transparent via-slate-200 to-transparent" />
                  </div>

                  <div className="grid gap-4 sm:grid-cols-2">
                    <SocialButton label="Google" icon="G" />
                    <SocialButton label="Microsoft" icon="⊞" />
                    <SocialButton label="Apple" icon="" />
                    <SocialButton label="Phone Number" icon="☎" />
                  </div>

                  <div className="mt-6 rounded-[22px] border border-[#E9EEF9] bg-[#F8FBFF] px-4 py-4">
                    <div className="flex items-center justify-between gap-3">
                      <div className="flex items-center gap-3 text-sm font-semibold text-slate-700">
                        <span className="flex h-8 w-8 items-center justify-center rounded-full bg-[#DBEAFE] text-[#2563EB]"><Shield /></span>
                        Your data is safe and encrypted
                      </div>
                      <span className="flex h-7 w-7 items-center justify-center rounded-full bg-emerald-100 text-emerald-600">✓</span>
                    </div>
                  </div>

                  <blockquote className="mt-6 rounded-3xl border border-[#F3E8C8] bg-[#FFF8F0] px-6 py-5 text-center text-[0.98rem] font-medium italic text-slate-700 shadow-sm">
                    <span className="text-2xl text-[#D6A04D]">“</span>
                    Every great learner has a great mentor. GuruAI is here for you.
                    <span className="text-2xl text-[#D6A04D]">”</span>
                  </blockquote>
                </div>
              </div>
            </section>
          </div>
        </div>
      </div>
    </main>
  );
}

function FeatureCard({ icon, title, description }: { icon: ReactNode; title: string; description: string }) {
  return (
    <div className="soft-card group rounded-[22px] p-5 transition-transform duration-300 hover:-translate-y-1">
      <div className="mb-4 flex h-12 w-12 items-center justify-center rounded-2xl bg-[#F5F0FF] text-[#6C4CF1] transition-transform duration-300 group-hover:scale-105">
        {icon}
      </div>
      <h3 className="text-base font-bold text-[#111827]">{title}</h3>
      <p className="mt-2 text-sm leading-6 text-slate-600">{description}</p>
    </div>
  );
}

function SocialButton({ icon, label }: { icon: string; label: string }) {
  return (
    <button type="button" className="flex h-15.5 items-center justify-center gap-3 rounded-[18px] border border-[#ECECEC] bg-white text-[0.98rem] font-semibold text-slate-800 transition-colors duration-200 hover:bg-[#FAFAFA]">
      <span className="text-xl">{icon}</span>
      {label}
    </button>
  );
}