# Third-party scripts for the home page

Loaded only by the public home page (`/` and `/bn`), see `web/static/home.js`. Self-hosted because the
page's security policy allows scripts from this site only.

| File | Version | Source | Licence |
| --- | --- | --- | --- |
| `gsap.min.js` | GSAP 3.15.1 | npm `gsap`, `dist/gsap.min.js` | GSAP Standard "No Charge" License (free, commercial use allowed): https://gsap.com/standard-license |
| `ScrollTrigger.min.js` | GSAP 3.15.1 | npm `gsap`, `dist/ScrollTrigger.min.js` | same as GSAP |
| `lenis.min.js` | Lenis 1.3.32 | npm `lenis`, `dist/lenis.min.js` | MIT |

To update: `npm i gsap lenis` in a scratch folder and copy the same files over (drop the
`sourceMappingURL` line, the maps are not shipped).
