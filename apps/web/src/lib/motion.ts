import { animate, inView, stagger } from "motion";

const reduced = () =>
  window.matchMedia("(prefers-reduced-motion: reduce)").matches;

// The single authored focal moment: the hero enters as one rehearsed,
// staggered sequence (rise + unblur). Everything below the fold reveals
// quietly on scroll with a plain rise, driven by Motion's inView.
export function setupMotion(): void {
  const heroItems = Array.from(
    document.querySelectorAll<HTMLElement>("[data-hero-item]"),
  );

  if (!reduced() && heroItems.length > 0) {
    animate(
      heroItems,
      {
        opacity: [0, 1],
        transform: ["translateY(18px)", "translateY(0px)"],
        filter: ["blur(6px)", "blur(0px)"],
      },
      { duration: 0.8, delay: stagger(0.09), easing: [0.16, 1, 0.3, 1] },
    );
  }

  document.querySelectorAll<HTMLElement>("[data-reveal]").forEach((el) => {
    if (reduced()) return;
    inView(
      el,
      () => {
        if (el.classList.contains("revealed")) return;
        el.classList.add("revealed");
      },
      { amount: 0.2, once: true },
    );
  });
}
