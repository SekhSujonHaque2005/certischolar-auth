(() => {
  const ICONS = {
    shield:
      '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="m9 12 2 2 4-4"/></svg>',
    docs:
      '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z"/><polyline points="14 2 14 8 20 8"/><path d="m9 15 2 2 4-4"/></svg>',
    award:
      '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="6"/><path d="M15.477 12.89 17 22l-5-3-5 3 1.523-9.11"/></svg>',
  };

  const DOORWAYS = {
    student: {
      photo: '/assets/hero-student.jpg',
      photoAlt: 'Lovely Professional University student smiling on campus',
      eyebrow: 'Student Doorway',
      kicker: 'Lovely Professional University',
      pill: 'Student Portal Access',
      words: ['Your', 'merit,', 'recognised.'],
      italicIndex: 2,
      desc: 'Sign in with your verified university account to submit marksheets and follow your scholarship tuition waiver.',
      headingPrefix: 'Sign in to your',
      headingAccent: 'student portal.',
      journey: [
        {
          step: '01',
          tab: 'Verify',
          icon: 'shield',
          title: 'Verified university sign-in',
          text: 'Use your passkey or trusted campus account without juggling extra passwords.',
        },
        {
          step: '02',
          tab: 'Review',
          icon: 'docs',
          title: 'Follow live campus checks',
          text: 'Track document verification and committee progress in real time.',
        },
        {
          step: '03',
          tab: 'Waiver',
          icon: 'award',
          title: 'Apply your tuition waiver',
          text: 'Carry one confirmed Scholar Passport across semesters cleanly.',
        },
      ],
    },
    staff: {
      photo: '/assets/lpu-campus.jpg',
      photoAlt: 'Lovely Professional University brick campus courtyard',
      eyebrow: 'University Team',
      kicker: 'Institutional Governance',
      pill: 'Staff & Committee Access',
      words: ['Fair', 'review,', 'made', 'clear.'],
      italicIndex: 3,
      desc: 'Your campus identity routes straight to your assigned document verification desk, committee room, or admin workspace.',
      headingPrefix: 'University team',
      headingAccent: 'sign in.',
      journey: [
        {
          step: '01',
          tab: 'Authenticate',
          icon: 'shield',
          title: 'Security-key verified staff access',
          text: 'Hardware or passkey sign-in confirms your institutional role automatically.',
        },
        {
          step: '02',
          tab: 'Inspect',
          icon: 'docs',
          title: 'Side-by-side record checks',
          text: 'Compare uploaded marksheets and verified board scores clearly.',
        },
        {
          step: '03',
          tab: 'Decide',
          icon: 'award',
          title: 'Accountable award decisions',
          text: 'Keep fair, traceable review records across campus scholarship teams.',
        },
      ],
    },
    agency: {
      photo: '/assets/scholars-convocation.jpg',
      photoAlt: 'Lovely Professional University graduating scholars in convocation robes',
      eyebrow: 'Partner Trust',
      kicker: 'Philanthropy & CSR',
      pill: 'Partner Trust Access',
      words: ['Every', 'grant,', 'accountable.'],
      italicIndex: 2,
      desc: 'Sign in with your approved sponsor identity to manage trust guidelines and view verified scholar progress.',
      headingPrefix: 'Partner trust',
      headingAccent: 'sign in.',
      journey: [
        {
          step: '01',
          tab: 'Sponsor',
          icon: 'shield',
          title: 'Trusted partner sign-in',
          text: 'Continue with your foundation identity linked to LPU sponsorships.',
        },
        {
          step: '02',
          tab: 'Verify',
          icon: 'docs',
          title: 'Confirmed student records',
          text: 'Ensure every educational grant supports an approved scholar.',
        },
        {
          step: '03',
          tab: 'Impact',
          icon: 'award',
          title: 'Privacy-safe impact reports',
          text: 'Review semester milestones without handling raw student paperwork.',
        },
      ],
    },
  };

  const ROLE_LABELS = {
    student: 'Enrolled Student',
    reviewer: 'Document Verification Officer',
    committee: 'Scholarship Committee Member',
    admin: 'University Administrator',
    agency: 'Partner Agency & CSR Sponsor',
  };

  const WORKSPACE_NAMES = {
    student: 'Student Scholarship Portal',
    reviewer: 'Document Verification Desk',
    committee: 'Scholarship Committee Workspace',
    admin: 'University Administration Workspace',
    agency: 'Partner Trust Portal',
  };

  const params = new URLSearchParams(window.location.search);
  const rawPortal = (params.get('portal') || 'student').toLowerCase();
  const normalizedPortal =
    rawPortal === 'reviewer' || rawPortal === 'committee' || rawPortal === 'admin'
      ? 'staff'
      : rawPortal;
  const cfg = DOORWAYS[normalizedPortal] || DOORWAYS.student;

  const form = document.getElementById('sign-in');
  const submit = document.getElementById('sso-submit');
  const submitLabel = document.getElementById('sso-submit-label');
  const statusEl = document.getElementById('status');
  const errorBox = document.getElementById('error');
  const errorText = document.getElementById('error-text');
  const checkCard = form ? form.closest('.cs-form')?.querySelector('.cs-check-card') : null;
  const widgetContainer = document.getElementById('security-check');
  const actions = document.getElementById('session-actions');
  const portal = document.getElementById('portal');
  const signOut = document.getElementById('sign-out');
  const sessionEmail = document.getElementById('session-email');
  const sessionRole = document.getElementById('session-role');
  const sessionPortalName = document.getElementById('session-portal-name');
  const prodRecoveryOpen = document.getElementById('prod-recovery-open');
  const prodRecoveryPanel = document.getElementById('prod-recovery-panel');
  const prodRecoveryBack = document.getElementById('prod-recovery-back');

  const portalStage = document.getElementById('portal-stage');
  const stagePhoto = document.getElementById('stage-photo');
  const stageEyebrow = document.getElementById('stage-eyebrow-text');
  const stageKicker = document.getElementById('stage-kicker');
  const stageHeadline = document.getElementById('stage-hero-headline');
  const stageDesc = document.getElementById('stage-desc');
  const doorwayPillText = document.getElementById('doorway-pill-text');
  const headingPrefix = document.getElementById('heading-prefix');
  const headingAccent = document.getElementById('heading-accent');
  const journeyCard = document.getElementById('stage-journey-card');
  const journeyTabs = document.getElementById('journey-tabs');
  const journeyIcon = document.getElementById('journey-icon');
  const journeyCopy = document.getElementById('journey-copy');
  const journeyTitle = document.getElementById('journey-title');
  const journeyText = document.getElementById('journey-text');

  let widget;
  let token = '';
  let starting = false;
  let activeStepIndex = 0;
  let journeyInterval = null;

  /* Apply doorway visual copy safely via textContent & DOM nodes */
  stagePhoto.src = cfg.photo;
  stagePhoto.alt = cfg.photoAlt;
  stageEyebrow.textContent = cfg.eyebrow;
  stageKicker.textContent = cfg.kicker;
  stageDesc.textContent = cfg.desc;
  doorwayPillText.textContent = cfg.pill;
  headingPrefix.textContent = cfg.headingPrefix;
  headingAccent.textContent = cfg.headingAccent;

  stageHeadline.textContent = '';
  cfg.words.forEach((word, idx) => {
    const el = document.createElement(idx === cfg.italicIndex ? 'em' : 'span');
    el.className = 'cs-word';
    el.textContent = word;
    stageHeadline.appendChild(el);
  });

  /* Build stable Liquid Glass journey tabs once */
  cfg.journey.forEach((item, index) => {
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'cs-journey-tab';
    btn.setAttribute('role', 'tab');
    btn.setAttribute('aria-selected', String(index === 0));
    btn.dataset.stepIndex = String(index);

    const dot = document.createElement('span');
    dot.className = 'cs-journey-dot';
    dot.setAttribute('aria-hidden', 'true');

    const label = document.createElement('span');
    label.textContent = item.tab;

    btn.append(dot, label);
    journeyTabs.appendChild(btn);
  });

  function updateJourneyTabsState() {
    journeyTabs.setAttribute('data-step', String(activeStepIndex));
    const buttons = journeyTabs.querySelectorAll('.cs-journey-tab');
    buttons.forEach((btn, index) => {
      btn.setAttribute('aria-selected', String(index === activeStepIndex));
    });
  }

  function selectJourneyStep(index, animateSwap) {
    activeStepIndex = index % cfg.journey.length;
    const item = cfg.journey[activeStepIndex];
    updateJourneyTabsState();

    if (!animateSwap) {
      journeyIcon.innerHTML = ICONS[item.icon] || ICONS.shield;
      journeyTitle.textContent = item.title;
      journeyText.textContent = item.text;
      return;
    }

    journeyCopy.classList.add('is-swapping');
    setTimeout(() => {
      journeyIcon.innerHTML = ICONS[item.icon] || ICONS.shield;
      journeyTitle.textContent = item.title;
      journeyText.textContent = item.text;
      journeyCopy.classList.remove('is-swapping');
    }, 170);
  }

  function startJourneyCycle() {
    if (journeyInterval) clearInterval(journeyInterval);
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    journeyInterval = setInterval(() => {
      const pausedHover = portalStage && portalStage.matches(':hover');
      const pausedFocus = journeyTabs && journeyTabs.contains(document.activeElement);
      if (pausedHover || pausedFocus) return;
      selectJourneyStep(activeStepIndex + 1, true);
    }, 4600);
  }

  selectJourneyStep(0, false);
  startJourneyCycle();

  journeyTabs.addEventListener('click', (event) => {
    const btn = event.target.closest('[data-step-index]');
    if (!btn) return;
    selectJourneyStep(Number(btn.dataset.stepIndex), true);
    startJourneyCycle();
  });

  journeyTabs.addEventListener('keydown', (event) => {
    const keys = ['ArrowRight', 'ArrowLeft', 'Home', 'End'];
    if (!keys.includes(event.key)) return;
    event.preventDefault();
    const total = cfg.journey.length;
    let next = activeStepIndex;
    if (event.key === 'ArrowRight') next = (activeStepIndex + 1) % total;
    if (event.key === 'ArrowLeft') next = (activeStepIndex - 1 + total) % total;
    if (event.key === 'Home') next = 0;
    if (event.key === 'End') next = total - 1;
    selectJourneyStep(next, true);
    startJourneyCycle();
    const nextBtn = journeyTabs.querySelector('[data-step-index="' + next + '"]');
    if (nextBtn) nextBtn.focus();
  });

  /* Subtle 60fps pointer spotlight + 3D perspective card tilt */
  const prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const finePointer = window.matchMedia('(pointer: fine)').matches;

  if (!prefersReduced && finePointer && portalStage) {
    let targetMx = 50;
    let targetMy = 30;
    let currentMx = 50;
    let currentMy = 30;
    let rafActive = false;

    function tickSpotlight() {
      currentMx += (targetMx - currentMx) * 0.14;
      currentMy += (targetMy - currentMy) * 0.14;
      portalStage.style.setProperty('--mx', currentMx.toFixed(1) + '%');
      portalStage.style.setProperty('--my', currentMy.toFixed(1) + '%');

      if (Math.abs(targetMx - currentMx) > 0.15 || Math.abs(targetMy - currentMy) > 0.15) {
        requestAnimationFrame(tickSpotlight);
      } else {
        rafActive = false;
      }
    }

    portalStage.addEventListener('pointermove', (event) => {
      const rect = portalStage.getBoundingClientRect();
      targetMx = ((event.clientX - rect.left) / rect.width) * 100;
      targetMy = ((event.clientY - rect.top) / rect.height) * 100;
      if (!rafActive) {
        rafActive = true;
        requestAnimationFrame(tickSpotlight);
      }
    });
  }

  if (!prefersReduced && finePointer && journeyCard) {
    journeyCard.addEventListener('pointermove', (event) => {
      const rect = journeyCard.getBoundingClientRect();
      const px = (event.clientX - rect.left) / rect.width;
      const py = (event.clientY - rect.top) / rect.height;
      journeyCard.style.setProperty('--rx', ((0.5 - py) * 4.5).toFixed(2) + 'deg');
      journeyCard.style.setProperty('--ry', ((px - 0.5) * 4.5).toFixed(2) + 'deg');
      journeyCard.style.setProperty('--gx', (px * 100).toFixed(1) + '%');
      journeyCard.style.setProperty('--gy', (py * 100).toFixed(1) + '%');
    });

    journeyCard.addEventListener('pointerleave', () => {
      journeyCard.style.setProperty('--rx', '0deg');
      journeyCard.style.setProperty('--ry', '0deg');
    });
  }

  /* Turnstile & OIDC Session Logic */
  function showError(message) {
    errorText.textContent = message;
    errorBox.hidden = !message;
  }

  function setSubmitLabel(text, busy) {
    const roll = submit.querySelector('.cs-btn-roll-inner');
    const spans = roll ? roll.querySelectorAll('span') : [];
    if (submitLabel) submitLabel.textContent = text;
    spans.forEach((sp) => {
      sp.textContent = text;
    });

    const existing = submit.querySelector('.cs-spinner');
    if (busy) {
      if (!existing) {
        const sp = document.createElement('span');
        sp.className = 'cs-spinner';
        sp.setAttribute('aria-hidden', 'true');
        submit.prepend(sp);
      }
    } else if (existing) {
      existing.remove();
    }
  }

  function setToken(value) {
    token = value;
    submit.disabled = starting || !token;
    if (checkCard) checkCard.classList.toggle('is-ready', Boolean(token));
  }

  function showSignIn() {
    actions.hidden = true;
    if (prodRecoveryPanel) prodRecoveryPanel.hidden = true;
    form.hidden = false;
    headingPrefix.textContent = cfg.headingPrefix;
    headingAccent.textContent = cfg.headingAccent;
    statusEl.textContent = 'Use your institution or partner account to continue.';
    setSubmitLabel('Continue with single sign-on', false);

    if (widget !== undefined) {
      setToken('');
      window.turnstile.reset(widget);
      return;
    }

    const script = document.createElement('script');
    script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit';
    script.onload = () => {
      if (!window.turnstile || typeof window.turnstile.render !== 'function') {
        showError('The security check could not initialize. Reload this page to try again.');
        return;
      }
      widget = window.turnstile.render(widgetContainer, {
        sitekey: widgetContainer.dataset.sitekey,
        action: 'login',
        theme: 'light',
        size: widgetContainer.clientWidth < 300 ? 'compact' : 'flexible',
        'response-field': false,
        callback: setToken,
        'expired-callback': () => setToken(''),
        'error-callback': () => {
          setToken('');
          showError('The security check is unavailable. Reload this page to try again.');
        },
      });
    };
    script.onerror = () => showError('The security check could not load. Reload this page to try again.');
    document.head.append(script);
  }

  function showProdRecovery(pushHistory) {
    actions.hidden = true;
    form.hidden = true;
    if (prodRecoveryPanel) prodRecoveryPanel.hidden = false;
    showError('');
    headingPrefix.textContent = 'Account & passkey';
    headingAccent.textContent = 'recovery.';
    statusEl.textContent = 'Recover campus sign-in access through your institution.';
    if (pushHistory) {
      const next = new URL(window.location.href);
      next.pathname = '/forgot-password';
      window.history.pushState(null, '', next.pathname + next.search);
    }
  }

  if (prodRecoveryOpen) {
    prodRecoveryOpen.addEventListener('click', () => showProdRecovery(true));
  }
  if (prodRecoveryBack) {
    prodRecoveryBack.addEventListener('click', () => {
      const next = new URL(window.location.href);
      next.pathname = '/login';
      window.history.pushState(null, '', next.pathname + next.search);
      showSignIn();
    });
  }

  async function loadSession() {
    try {
      const response = await fetch('/v1/auth/session');
      if (response.status === 401) {
        const result = new URLSearchParams(window.location.search).get('signin');
        if (result === 'failed') showError('Sign-in could not be completed. Check that your account has access and try again.');
        if (result === 'unavailable') showError('The sign-in service is temporarily unavailable. Try again.');
        if (result) {
          const clean = new URL(window.location.href);
          clean.searchParams.delete('signin');
          window.history.replaceState(null, '', clean.pathname + clean.search);
        }
        if (window.location.pathname.toLowerCase().includes('forgot-password')) {
          showProdRecovery(false);
        } else {
          showSignIn();
        }
        return;
      }
      if (!response.ok) throw new Error();
      const session = await response.json();
      const roleKey = (session.claims && session.claims.primary_role) || 'student';

      portal.href = session.redirect_url;
      headingPrefix.textContent = 'Welcome';
      headingAccent.textContent = 'back.';
      statusEl.textContent = 'Your institutional session is active.';
      sessionEmail.textContent = (session.claims && session.claims.email) || '-';
      sessionRole.textContent = ROLE_LABELS[roleKey] || roleKey;
      sessionPortalName.textContent = WORKSPACE_NAMES[roleKey] || 'CertiScholar Portal';
      actions.hidden = false;
    } catch {
      statusEl.textContent = 'Could not check your session. Reload this page to try again.';
    }
  }

  form.addEventListener('submit', async (event) => {
    event.preventDefault();
    if (!token || starting) return;
    showError('');
    starting = true;
    submit.disabled = true;
    setSubmitLabel('Connecting to sign-in...', true);

    try {
      const response = await fetch('/v1/auth/oidc/start', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ turnstile_token: token }),
      });
      const result = await response.json().catch(() => ({}));
      if (!response.ok || !result.authorization_url) {
        throw new Error(result.error || 'Could not start sign-in. Try again.');
      }
      window.location.assign(result.authorization_url);
    } catch (failure) {
      showError(failure instanceof TypeError ? 'Could not reach the sign-in service. Try again.' : failure.message);
      starting = false;
      setSubmitLabel('Continue with single sign-on', false);
      setToken('');
      if (window.turnstile && widget !== undefined) {
        window.turnstile.reset(widget);
      }
    }
  });

  signOut.addEventListener('click', async () => {
    signOut.disabled = true;
    showError('');
    try {
      const response = await fetch('/v1/auth/logout', { method: 'POST' });
      if (!response.ok) throw new Error();
      showSignIn();
    } catch {
      showError('Could not sign out. Try again.');
    } finally {
      signOut.disabled = false;
    }
  });

  loadSession();
})();
