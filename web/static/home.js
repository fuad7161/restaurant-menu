// Bosho home page: smooth scrolling, the hero's opening sequence, scroll reveals, the product
// showcase and the small interactive pictures. Loaded only on / and /bn (see "home_head").
//
// Rules this file keeps:
// - The page is complete without it. Hidden starting states are set here, in JavaScript, never in
//   CSS, except the hero intro, which waits on the "motion" class (set by the inline script in
//   "home_head" only when motion is allowed, and removed again if this file does not arrive).
// - State (which showcase step is active, which loops run, the header) uses plain browser APIs, so
//   it works without GSAP. GSAP only animates, inside gsap.matchMedia, which undoes everything by
//   itself when reduced motion is switched on or the screen size changes.
// - Only transform, opacity and clip-path are animated; loops run only while on screen.
(function () {
  'use strict';
  var d = document, root = d.documentElement, body = d.body;
  if (!body || !body.classList.contains('home')) return;
  window.boshoHome = true; // tells the inline fallback timer that the intro is in hand

  var gsap = window.gsap, ST = window.ScrollTrigger;
  var reduceMQ = matchMedia('(prefers-reduced-motion: reduce)');
  var wideMQ = matchMedia('(min-width: 961px)');
  var hoverMQ = matchMedia('(hover: hover) and (pointer: fine)');
  var bn = root.lang === 'bn';
  var lenis = null;

  if (!gsap || !ST) { root.classList.remove('motion'); }
  else { gsap.registerPlugin(ST); }
  var animate = !!gsap && !reduceMQ.matches;

  function $(s, el) { return (el || d).querySelector(s); }
  function $$(s, el) { return Array.prototype.slice.call((el || d).querySelectorAll(s)); }
  function digits(n) {
    var s = String(n);
    return bn ? s.replace(/\d/g, function (c) { return '০১২৩৪৫৬৭৮৯'[c]; }) : s;
  }

  // ---------- smooth scrolling (Lenis): wheel and trackpad only; touch keeps the native scroll ----------
  function initLenis() {
    if (!animate || !window.Lenis) return;
    lenis = new window.Lenis({ lerp: 0.12, smoothWheel: true, wheelMultiplier: 1 });
    lenis.on('scroll', ST.update);
    gsap.ticker.add(function (t) { if (lenis) lenis.raf(t * 1000); });
    gsap.ticker.lagSmoothing(0);
    reduceMQ.addEventListener('change', function (e) { if (e.matches && lenis) { lenis.destroy(); lenis = null; } });
  }

  // Sections keep clear of the fixed header with CSS scroll-margin-top, which both Lenis and
  // scrollIntoView respect, so in-page links pass no offset of their own.
  function scrollToEl(el, offset) {
    var behavior = reduceMQ.matches ? 'auto' : 'smooth';
    if (lenis) lenis.scrollTo(el, { offset: offset, duration: 1.2, easing: function (t) { return 1 - Math.pow(1 - t, 4); } });
    else if (!offset) el.scrollIntoView({ behavior: behavior, block: 'start' });
    else window.scrollTo({ top: el.getBoundingClientRect().top + window.pageYOffset + offset, behavior: behavior });
  }

  // In-page links glide to their section, below the header, and move keyboard focus there too.
  function initAnchors() {
    d.addEventListener('click', function (e) {
      var a = e.target.closest && e.target.closest('a[href^="#"]');
      if (!a || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey) return;
      var id = a.getAttribute('href');
      var target = id.length > 1 && d.getElementById(id.slice(1));
      if (!target) return;
      e.preventDefault();
      menu.close(false);
      scrollToEl(target, 0);
      if (history.pushState) history.pushState(null, '', id);
      if (!target.hasAttribute('tabindex')) target.setAttribute('tabindex', '-1');
      target.focus({ preventScroll: true });
    });
  }

  // ---------- header: frosted once the page moves, out of the way while reading down ----------
  function initHeader() {
    var hdr = $('[data-hdr]');
    if (!hdr) return;
    var lastY = window.pageYOffset, ticking = false;
    function update() {
      ticking = false;
      var y = window.pageYOffset, dy = y - lastY;
      hdr.classList.toggle('is-scrolled', y > 8);
      if (menu.isOpen() || hdr.contains(d.activeElement) || y < 600) hdr.classList.remove('is-hidden');
      else if (dy > 6) hdr.classList.add('is-hidden');
      else if (dy < -6) hdr.classList.remove('is-hidden');
      if (Math.abs(dy) > 6) lastY = y;
    }
    window.addEventListener('scroll', function () { if (!ticking) { ticking = true; requestAnimationFrame(update); } }, { passive: true });
    hdr.addEventListener('focusin', function () { hdr.classList.remove('is-hidden'); });
    update();
  }

  // ---------- phone menu ----------
  var menu = (function () {
    var btn = $('.burger'), panel = $('#mnav'), open = false;
    function focusables() { return [btn].concat($$('a, button', panel)); }
    function onKey(e) {
      if (e.key === 'Escape') { close(true); return; }
      if (e.key !== 'Tab') return;
      var f = focusables(), i = f.indexOf(d.activeElement);
      if (e.shiftKey && i <= 0) { e.preventDefault(); f[f.length - 1].focus(); }
      else if (!e.shiftKey && i === f.length - 1) { e.preventDefault(); f[0].focus(); }
    }
    function lock(on) {
      if (lenis) { if (on) lenis.stop(); else lenis.start(); }
      root.style.overflow = on ? 'hidden' : '';
    }
    function show() {
      if (!panel || open) return;
      open = true;
      panel.hidden = false;
      btn.setAttribute('aria-expanded', 'true');
      btn.setAttribute('aria-label', btn.dataset.close);
      lock(true);
      d.addEventListener('keydown', onKey);
      if (animate) {
        gsap.killTweensOf(panel);
        gsap.fromTo(panel, { opacity: 0 }, { opacity: 1, duration: 0.3, ease: 'power2.out' });
        gsap.fromTo($$('.mnav-links a, .mnav-foot > *', panel), { opacity: 0, y: 18 }, { opacity: 1, y: 0, duration: 0.7, ease: 'expo.out', stagger: 0.04, delay: 0.05 });
      }
      var first = $('a', panel);
      if (first) first.focus({ preventScroll: true });
    }
    function close(refocus) {
      if (!open) return;
      open = false;
      btn.setAttribute('aria-expanded', 'false');
      btn.setAttribute('aria-label', btn.dataset.open);
      lock(false);
      d.removeEventListener('keydown', onKey);
      var done = function () { panel.hidden = true; };
      if (animate) { gsap.killTweensOf(panel); gsap.to(panel, { opacity: 0, duration: 0.22, ease: 'power2.in', onComplete: done }); }
      else done();
      if (refocus) btn.focus();
    }
    if (btn && panel) {
      btn.addEventListener('click', function () { if (open) close(true); else show(); });
      wideMQ.addEventListener('change', function (e) { if (e.matches) close(false); });
    }
    return { close: close, isOpen: function () { return open; } };
  })();

  // ---------- loops run only while on screen ----------
  function initPlay() {
    var els = $$('.hero-bg, .hero-stage, .marquee, .why-vis, .bx-vis, .story-stage');
    if (!('IntersectionObserver' in window)) return;
    var io = new IntersectionObserver(function (entries) {
      entries.forEach(function (en) { en.target.classList.toggle('is-playing', en.isIntersecting); });
    }, { rootMargin: '80px 0px' });
    els.forEach(function (el) { el.setAttribute('data-play', ''); io.observe(el); });
  }

  // ---------- hero: the third dish is added and taken out again, and the kitchen ticket follows ----------
  function initHeroLoop() {
    var stage = $('[data-stage]');
    if (!stage || reduceMQ.matches) return;
    var on = false, timer = null, visible = true, ready = false;
    function tick() {
      on = !on;
      stage.classList.toggle('is-added', on);
      timer = setTimeout(tick, on ? 3600 : 2200);
    }
    function run(go) {
      clearTimeout(timer); timer = null;
      if (go && ready) timer = setTimeout(tick, on ? 3600 : 1400);
    }
    if ('IntersectionObserver' in window) {
      new IntersectionObserver(function (en) { visible = en[0].isIntersecting; run(visible && !d.hidden); }).observe(stage);
    }
    d.addEventListener('visibilitychange', function () { run(visible && !d.hidden); });
    return function start() { ready = true; run(visible && !d.hidden); };
  }

  // Wraps each word of the heading in a span, keeping inner elements (the softer second sentence).
  function splitWords(el) {
    var words = [];
    (function walk(node) {
      Array.prototype.slice.call(node.childNodes).forEach(function (c) {
        if (c.nodeType === 1) { walk(c); return; }
        if (c.nodeType !== 3 || !c.nodeValue.trim()) return;
        var frag = d.createDocumentFragment();
        c.nodeValue.split(/(\s+)/).forEach(function (part) {
          if (!part) return;
          if (/^\s+$/.test(part)) { frag.appendChild(d.createTextNode(part)); return; }
          var w = d.createElement('span');
          w.className = 'w';
          w.textContent = part;
          frag.appendChild(w);
          words.push(w);
        });
        node.replaceChild(frag, c);
      });
    })(el);
    return words;
  }

  // ---------- hero intro: background, eyebrow, heading word by word, text, buttons, phone, then
  // the cards one at a time. Nothing moves at once; every step eases out. ----------
  function initHeroIntro(startLoop) {
    var hero = $('[data-hero-sec]');
    if (!hero) return;
    if (!animate || !root.classList.contains('motion')) { if (startLoop) startLoop(); return; }
    var title = $('[data-split]', hero);
    var words = title ? splitWords(title) : [];
    var cards = ['.fc-ticket', '.fc-ready', '.fc-qr', '.fc-paid', '.fc-review'].map(function (s) { return $(s + ' [data-intro-card]', hero); }).filter(Boolean);
    var all = $$('.hero-bg, [data-intro], [data-intro-phone], [data-intro-card]', hero);
    var tl = gsap.timeline({ defaults: { ease: 'expo.out' }, delay: 0.1 });
    tl.to('.hero-bg', { opacity: 1, duration: 1.8, ease: 'power2.out' }, 0)
      .fromTo('.eyebrow', { opacity: 0, y: 14 }, { opacity: 1, y: 0, duration: 1 }, 0.15)
      .set(title, { opacity: 1 }, 0.25)
      .fromTo(words, { opacity: 0, y: '0.42em' }, { opacity: 1, y: 0, duration: 1.15, stagger: 0.04 }, 0.25)
      .fromTo('.hero-lead', { opacity: 0, y: 16 }, { opacity: 1, y: 0, duration: 1.1 }, 0.6)
      .set('.hero-ctas', { opacity: 1 }, 0.72)
      .fromTo('.hero-ctas .hbtn', { opacity: 0, y: 14 }, { opacity: 1, y: 0, duration: 1, stagger: 0.09 }, 0.72)
      .fromTo('.hero-call', { opacity: 0 }, { opacity: 1, duration: 1 }, 0.95)
      .fromTo('[data-intro-phone]', { opacity: 0, y: 70, scale: 0.94 }, { opacity: 1, y: 0, scale: 1, duration: 1.6 }, 0.8)
      .fromTo(cards, { opacity: 0, y: 26, scale: 0.9 }, { opacity: 1, y: 0, scale: 1, duration: 1.2, stagger: 0.14 }, 1.15);
    tl.eventCallback('onComplete', function () {
      root.classList.remove('motion');
      gsap.set(all.concat(words, $$('.hero-ctas .hbtn', hero)), { clearProps: 'opacity,transform' });
      if (startLoop) startLoop();
    });
  }

  // ---------- scroll reveals, parallax and the scrubbed lines (GSAP, desktop and phone variants) ----------
  function initScroll() {
    if (!animate) return;
    var mm = gsap.matchMedia();
    mm.add({ motion: '(prefers-reduced-motion: no-preference)', wide: '(min-width: 761px)' }, function (ctx) {
      // with named conditions this runs whenever either one matches: nothing moves under reduced motion
      if (!ctx.conditions.motion) return;
      var wide = ctx.conditions.wide;

      // headings and blocks rise in once; a section heading's lines one after another
      $$('[data-reveal]').forEach(function (el) {
        var targets = el.classList.contains('sec-head') || el.classList.contains('contact-head') ? el.children : el;
        gsap.fromTo(targets, { opacity: 0, y: 28 }, {
          opacity: 1, y: 0, duration: 1.1, ease: 'expo.out', stagger: 0.08,
          scrollTrigger: { trigger: el, start: 'top 88%', once: true }
        });
      });
      // groups of cards come in one after another
      $$('[data-stagger]').forEach(function (el) {
        gsap.fromTo(el.children, { opacity: 0, y: 36 }, {
          opacity: 1, y: 0, duration: 1.1, ease: 'expo.out', stagger: 0.08,
          scrollTrigger: { trigger: el, start: 'top 86%', once: true }
        });
      });
      // pictures open from a slightly smaller frame, their contents settling in
      $$('[data-clip]').forEach(function (el) {
        var tl = gsap.timeline({ scrollTrigger: { trigger: el, start: 'top 85%', once: true } });
        tl.fromTo(el, { clipPath: 'inset(10% 6% 10% 6% round 32px)', opacity: 0.4 }, { clipPath: 'inset(0% 0% 0% 0% round 32px)', opacity: 1, duration: 1.5, ease: 'expo.out', clearProps: 'clipPath' });
        if (el.firstElementChild) tl.fromTo(el.firstElementChild, { scale: 1.08 }, { scale: 1, duration: 1.6, ease: 'expo.out' }, 0);
      });
      // the closing report's bars and the sales chart grow when seen
      $$('.v-close i').forEach(function (bar, i) {
        gsap.fromTo(bar, { scaleX: 0 }, { scaleX: 1, duration: 1.2, ease: 'expo.out', delay: 0.4 + i * 0.08, scrollTrigger: { trigger: bar.closest('.why-vis'), start: 'top 75%', once: true } });
      });
      gsap.fromTo('.chart-bars i', { scaleY: 0 }, { scaleY: 1, duration: 1.1, ease: 'expo.out', stagger: 0.06, scrollTrigger: { trigger: '.chart', start: 'top 88%', once: true } });
      // numbers count up to their value
      $$('[data-count]').forEach(function (el) {
        var to = +el.dataset.count, o = { v: 0 };
        el.textContent = digits(0);
        gsap.to(o, { v: to, duration: 1.6, ease: 'power3.out', scrollTrigger: { trigger: el, start: 'top 90%', once: true },
          onUpdate: function () { el.textContent = digits(Math.round(o.v)); } });
      });

      // the setup line fills as you scroll and each step lights up as the line reaches it
      var steps = $('[data-steps]');
      if (steps) {
        var stps = $$('.stp', steps);
        ST.create({
          trigger: steps, start: 'top 72%', end: 'bottom 55%', scrub: 0.6,
          onUpdate: function (self) {
            var p = self.progress;
            steps.style.setProperty('--p', p.toFixed(4));
            stps.forEach(function (s, i) { s.classList.toggle('is-on', p >= i / (stps.length - 1) - 0.02); });
          }
        });
      }
      // the showcase's progress line beside the steps (wide screens)
      var ol = $('.story-steps');
      if (ol && wideMQ.matches) {
        ST.create({ trigger: ol, start: 'top center', end: 'bottom center', scrub: 0.4,
          onUpdate: function (self) { ol.style.setProperty('--p', self.progress.toFixed(4)); } });
      }

      // depth: background glows lag behind, the hero's cards drift at their own speeds (not on phones)
      if (wide) {
        $$('.hero [data-speed]').forEach(function (el) {
          var s = parseFloat(el.dataset.speed) || 0;
          gsap.to(el, { y: function () { return -s * 600; }, ease: 'none', scrollTrigger: { trigger: '.hero', start: 'top top', end: 'bottom top', scrub: true } });
        });
        gsap.to('.hero-stage .phone', { y: -40, ease: 'none', scrollTrigger: { trigger: '.hero', start: 'top top', end: 'bottom top', scrub: true } });
        $$('.cta-bg [data-speed]').forEach(function (el) {
          var s = parseFloat(el.dataset.speed) || 0;
          gsap.fromTo(el, { y: s * -300 }, { y: s * 300, ease: 'none', scrollTrigger: { trigger: '.cta-block', start: 'top bottom', end: 'bottom top', scrub: true } });
        });
        $$('[data-drift]').forEach(function (el) {
          gsap.fromTo(el, { y: 36 }, { y: -36, ease: 'none', scrollTrigger: { trigger: el.parentNode, start: 'top bottom', end: 'bottom top', scrub: true } });
        });
      }
      return function () { // undone: final numbers, full lines, every step lit
        $$('[data-count]').forEach(function (el) { el.textContent = digits(el.dataset.count); });
        if (steps) { steps.style.removeProperty('--p'); $$('.stp', steps).forEach(function (s) { s.classList.add('is-on'); }); }
      };
    });
    // positions change once the fonts are in
    if (d.fonts && d.fonts.ready) d.fonts.ready.then(function () { ST.refresh(); });
  }

  // ---------- product showcase: one phone, four steps ----------
  function initStory() {
    var sec = $('[data-story]');
    if (!sec) return;
    var steps = $$('.story-step', sec), tabs = $$('.story-tab', sec), dots = $$('.story-dots i', sec);
    var screens = $('[data-screens]', sec), ol = $('.story-steps', sec), active = 0;
    function set(i) {
      if (i === active) return;
      active = i;
      steps.forEach(function (s, k) { s.classList.toggle('is-active', k === i); });
      tabs.forEach(function (t, k) { t.setAttribute('aria-pressed', k === i ? 'true' : 'false'); });
      dots.forEach(function (t, k) { t.classList.toggle('on', k === i); });
      screens.setAttribute('data-active', i);
      if (!animate) ol.style.setProperty('--p', ((i + 1) / steps.length).toFixed(3));
    }
    // wide screens: the step crossing the middle of the window is the active one
    if ('IntersectionObserver' in window) {
      var io = new IntersectionObserver(function (entries) {
        if (!wideMQ.matches) return;
        entries.forEach(function (en) { if (en.isIntersecting) set(steps.indexOf(en.target)); });
      }, { rootMargin: '-50% 0px -50% 0px' });
      steps.forEach(function (s) { io.observe(s); });
    }
    // phones: the steps are cards in a row; the one in the middle is active
    var ticking = false;
    ol.addEventListener('scroll', function () {
      if (wideMQ.matches || ticking) return;
      ticking = true;
      requestAnimationFrame(function () {
        ticking = false;
        var mid = ol.scrollLeft + ol.clientWidth / 2, best = 0, bestD = Infinity;
        steps.forEach(function (s, k) { var c = s.offsetLeft + s.offsetWidth / 2, dd = Math.abs(c - mid); if (dd < bestD) { bestD = dd; best = k; } });
        set(best);
      });
    }, { passive: true });
    tabs.forEach(function (t, k) {
      t.addEventListener('click', function () {
        var s = steps[k];
        if (wideMQ.matches) scrollToEl(s, -(window.innerHeight / 2 - s.offsetHeight / 2));
        else { ol.scrollTo({ left: s.offsetLeft - (ol.clientWidth - s.offsetWidth) / 2, behavior: reduceMQ.matches ? 'auto' : 'smooth' }); set(k); }
      });
    });
    ol.setAttribute('data-lenis-prevent-touch', '');
  }

  // ---------- features: pick a brand colour; a soft light follows the pointer on the cards ----------
  function initFeatures() {
    var brand = $('[data-brand]');
    if (brand) {
      var sw = $$('.swatch', brand);
      sw.forEach(function (b) {
        b.addEventListener('click', function () {
          brand.style.setProperty('--pick', b.dataset.color);
          sw.forEach(function (o) { o.setAttribute('aria-pressed', o === b ? 'true' : 'false'); });
        });
      });
    }
    if (!hoverMQ.matches) return;
    $$('.bx').forEach(function (card) {
      var raf = 0, x = 0, y = 0;
      card.addEventListener('pointermove', function (e) {
        var r = card.getBoundingClientRect();
        x = e.clientX - r.left; y = e.clientY - r.top;
        if (raf) return;
        raf = requestAnimationFrame(function () { raf = 0; card.style.setProperty('--mx', x + 'px'); card.style.setProperty('--my', y + 'px'); });
      });
    });
  }

  // Without motion, the setup steps are simply all lit.
  function initStatic() {
    if (animate) return;
    $$('.stp').forEach(function (s) { s.classList.add('is-on'); });
  }

  initLenis();
  initAnchors();
  initHeader();
  initPlay();
  var startLoop = initHeroLoop();
  initHeroIntro(startLoop);
  initScroll();
  initStory();
  initFeatures();
  initStatic();
})();

// The language dropdown (a <details> in the header) works on its own; this closes it on a click
// outside it, on Esc, and after a language is picked.
(function () {
  'use strict';
  var dd = document.querySelector('[data-langdd]');
  if (!dd) return;
  document.addEventListener('click', function (e) {
    if (dd.open && !dd.contains(e.target)) dd.open = false;
  });
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape' && dd.open) { dd.open = false; dd.querySelector('summary').focus(); }
  });
})();
