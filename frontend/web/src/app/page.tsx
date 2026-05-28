import Link from "next/link";

const highlights = [
  { title: "Personalized Mentor", description: "Adaptive guidance that feels calm, human, and student-first." },
  { title: "Track Progress", description: "Clear milestones, learning streaks, and visible improvement." },
  { title: "Real-Time Doubts", description: "Ask questions, get help, and keep momentum without friction." },
  { title: "Safe & Secure", description: "Protected access with modern auth and session handling." },
];

export default function LandingPage() {
  return (
    <main className="guruai-shell min-h-screen overflow-hidden text-slate-900">
      <div className="guruai-grid min-h-screen">
        <div className="mx-auto flex min-h-screen w-full max-w-400 flex-col px-6 py-6 lg:px-8">
          <header className="mb-8 flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-[#111827] text-white shadow-lg shadow-[#6C4CF1]/20">
                <span className="text-xl">🎓</span>
              </div>
              <div>
                <div className="text-[1.9rem] font-extrabold tracking-tight text-[#111827]">
                  Guru<span className="text-[#6C4CF1]">AI</span>
                </div>
                <p className="text-xs font-medium uppercase tracking-[0.28em] text-slate-500">Your personal learning space</p>
              </div>
            </div>

            <div className="flex items-center gap-3">
              <Link href="/login" className="rounded-full border border-[#D8CCFF] bg-white/80 px-5 py-3 text-sm font-semibold text-[#6C4CF1] shadow-sm backdrop-blur transition hover:bg-white">
                Login
              </Link>
              <Link href="/register" className="rounded-full bg-[linear-gradient(135deg,#6C4CF1,#8B6BFF)] px-5 py-3 text-sm font-semibold text-white shadow-[0_20px_40px_rgba(108,76,241,0.28)] transition hover:-translate-y-0.5">
                Register Free
              </Link>
            </div>
          </header>

          <div className="grid flex-1 gap-10 lg:grid-cols-[52%_48%] lg:gap-12">
            <section className="flex flex-col justify-between rounded-[36px] px-2 pb-4 lg:px-4 lg:py-2">
              <div className="max-w-155">
                <div className="mb-8 inline-flex items-center gap-2 rounded-full border border-[#D8CCFF] bg-white/70 px-4 py-2 text-sm font-semibold text-[#6C4CF1] shadow-sm backdrop-blur">
                  Welcome to your AI learning home
                </div>

                <h1 className="max-w-155 text-[3.2rem] font-black leading-[1.02] tracking-[-0.08em] text-[#111827] sm:text-[4rem] lg:text-[4.75rem]">
                  A personal
                  <br />
                  mentor space for
                  <br />
                  <span className="text-gradient-purple">students</span>
                </h1>

                <p className="mt-6 max-w-135 text-lg leading-8 text-slate-600 sm:text-[1.15rem]">
                  GuruAI gives students a warm, premium learning home with progress tracking, AI guidance, and an experience that feels supportive from the first click.
                </p>
              </div>

              <div className="mt-10 grid gap-6 xl:grid-cols-[1fr_1fr]">
                {highlights.map((item) => (
                  <div key={item.title} className="soft-card rounded-[30px] p-5">
                    <h2 className="text-lg font-bold text-slate-900">{item.title}</h2>
                    <p className="mt-1 text-sm leading-6 text-slate-600">{item.description}</p>
                  </div>
                ))}
              </div>

              <div className="mt-10 rounded-[36px] border border-white/70 bg-[linear-gradient(180deg,rgba(255,255,255,0.9),rgba(255,248,240,0.88))] p-5 shadow-[0_25px_60px_rgba(108,76,241,0.12)] lg:p-6">
                <div className="grid gap-4 xl:grid-cols-[1.1fr_0.9fr]">
                  <div className="rounded-[30px] bg-[radial-gradient(circle_at_20%_20%,rgba(255,236,205,0.95),rgba(255,255,255,0.98)_46%,rgba(238,231,255,0.92)_100%)] p-6">
                    <div className="text-sm font-semibold uppercase tracking-[0.28em] text-[#6C4CF1]">What users feel</div>
                    <p className="mt-4 text-2xl font-black tracking-[-0.06em] text-[#111827]">“This platform truly understands students.”</p>
                    <p className="mt-3 max-w-md text-sm leading-6 text-slate-600">
                      Open the login page when you are ready to continue, or create a new account in seconds.
                    </p>
                  </div>

                  <div className="grid gap-4">
                    <Link href="/login" className="flex items-center justify-center rounded-[20px] bg-[linear-gradient(135deg,#6C4CF1,#8B6BFF)] px-6 py-4 text-base font-bold text-white shadow-[0_20px_40px_rgba(108,76,241,0.35)] transition hover:-translate-y-0.5">
                      Login
                    </Link>
                    <Link href="/register" className="flex items-center justify-center rounded-[20px] border border-[#ECECEC] bg-white px-6 py-4 text-base font-bold text-[#111827] transition hover:bg-[#FAFAFA]">
                      Register
                    </Link>
                    <div className="rounded-[22px] border border-[#E9EEF9] bg-[#F8FBFF] px-4 py-4 text-sm font-medium text-slate-700">
                      Your data is safe and encrypted.
                    </div>
                  </div>
                </div>
              </div>
            </section>

            <section className="flex items-center justify-center lg:justify-end">
              <div className="glass-card w-full max-w-155 rounded-[36px] px-8 py-8 sm:px-10 sm:py-12 lg:px-12">
                <div className="flex items-start justify-between gap-4">
                  <div>
                    <p className="text-sm font-semibold uppercase tracking-[0.28em] text-slate-500">Quick access</p>
                    <h2 className="mt-3 text-[2.6rem] font-black tracking-[-0.06em] text-[#111827]">Login or Register</h2>
                    <p className="mt-3 max-w-md text-base leading-7 text-slate-600">
                      Choose the path that fits you best. The login page is ready for existing users, and the register page is ready for new learners.
                    </p>
                  </div>
                </div>

                <div className="mt-8 grid gap-4 sm:grid-cols-2">
                    <Link href="/login" className="shine flex h-17 items-center justify-center rounded-[20px] bg-[linear-gradient(135deg,#6C4CF1,#8B6BFF)] text-lg font-bold text-white shadow-[0_20px_40px_rgba(108,76,241,0.35)] transition-transform duration-300 hover:-translate-y-0.5 hover:scale-[1.01]">
                      Login
                    </Link>
                    <Link href="/register" className="flex h-17 items-center justify-center rounded-[20px] border border-[#ECECEC] bg-white text-lg font-bold text-[#111827] transition hover:bg-[#FAFAFA]">
                      Register
                    </Link>
                </div>

                <div className="mt-8 space-y-4">
                  <div className="soft-card rounded-[26px] p-5">
                    <p className="text-sm font-semibold uppercase tracking-[0.28em] text-slate-500">Why GuruAI</p>
                    <p className="mt-2 text-base leading-7 text-slate-600">
                      A calm, student-first environment for learning, tracking progress, and getting help without friction.
                    </p>
                  </div>
                  <div className="soft-card rounded-[26px] p-5">
                    <p className="text-sm font-semibold uppercase tracking-[0.28em] text-slate-500">Next step</p>
                    <p className="mt-2 text-base leading-7 text-slate-600">
                      Click Login if you already have an account, or Register to create one and go straight into the dashboard.
                    </p>
                  </div>
                </div>
              </div>
            </section>
          </div>
        </div>
      </div>
    </main>
  );
}