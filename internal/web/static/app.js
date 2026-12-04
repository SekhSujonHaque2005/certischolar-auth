(function () {
  const ICONS = {
    upload:
      '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z"/><polyline points="14 2 14 8 20 8"/><path d="m9 15 2 2 4-4"/></svg>',
    review:
      '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="m9 12 2 2 4-4"/></svg>',
    award:
      '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="8" r="6"/><path d="M15.477 12.89 17 22l-5-3-5 3 1.523-9.11"/></svg>',
    eye:
      '<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7Z"/><circle cx="12" cy="12" r="3"/></svg>',
    eyeOff:
      '<svg width="17" height="17" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M9.88 9.88a3 3 0 1 0 4.24 4.24"/><path d="M10.73 5.08A10.43 10.43 0 0 1 12 5c7 0 10 7 10 7a13.16 13.16 0 0 1-1.67 2.68"/><path d="M6.61 6.61A13.526 13.526 0 0 0 2 12s3 7 10 7a9.74 9.74 0 0 0 5.39-1.61"/><line x1="2" x2="22" y1="2" y2="22"/></svg>',
  };

  const PORTAL_CONTENT = {
    student: {
      photo: '/assets/hero-student.jpg',
      photoAlt: 'Lovely Professional University student smiling on campus',
      eyebrow: 'Student Doorway',
      kicker: 'Lovely Professional University',
      heroWords: ['Your', 'merit,', 'recognised.'],
      heroItalicIndex: 2,
      stageDesc:
        'Apply once with your academic marksheets and follow every step toward your tuition fee waiver.',
      journey: [
        {
          step: '01',
          tab: 'Submit',
          icon: 'upload',
          title: 'Submit your academic records',
          text: 'Upload board marksheets or verify straight from DigiLocker in seconds.',
        },
        {
          step: '02',
          tab: 'Review',
          icon: 'review',
          title: 'Follow live campus checks',
          text: 'See exact reviewer updates without waiting blindly at office counters.',
        },
        {
          step: '03',
          tab: 'Waiver',
          icon: 'award',
          title: 'Receive your fee waiver',
          text: 'Carry one verified Scholar Passport across semesters cleanly.',
        },
      ],
      loginPrefix: 'Sign in to your',
      loginAccent: 'student portal.',
      registerPrefix: 'Create your',
      registerAccent: 'student account.',
      loginSubtitle:
        'Enter your LPU registration number or university email and password.',
      registerSubtitle:
        'Register with your LPU details to apply for university scholarships.',
      identifierLabel: 'Registration Number or University Email',
      identifierPlaceholder: 'e.g. 12204819 or student@lpu.in',
      regIdLabel: 'Registration Number',
      regIdPlaceholder: 'e.g. 12209942',
      regEmailPlaceholder: 'student@lpu.in',
      allowRegister: true,
      quickHeading: 'Exploring without an account? Preview with a sample profile',
      quickAccounts: [
        {
          label: 'Ananya Sharma (Student)',
          id: 'student@lpu.in',
          pass: 'Scholar@2026',
        },
      ],
    },
    staff: {
      photo: '/assets/lpu-campus.jpg',
      photoAlt: 'Lovely Professional University brick campus courtyard',
      eyebrow: 'University Team',
      kicker: 'Institutional Governance',
      heroWords: ['Fair', 'review,', 'made', 'clear.'],
      heroItalicIndex: 3,
      stageDesc:
        'Your university sign-in opens the exact verification desk, committee room, or campus workspace assigned to you.',
      journey: [
        {
          step: '01',
          tab: 'Inspect',
          icon: 'upload',
          title: 'Side-by-side record checks',
          text: 'Compare uploaded marksheets and board verification data clearly.',
        },
        {
          step: '02',
          tab: 'Decide',
          icon: 'review',
          title: 'Committee quorum voting',
          text: 'Review borderline or special-category applications transparently.',
        },
        {
          step: '03',
          tab: 'Record',
          icon: 'award',
          title: 'Accountable campus decisions',
          text: 'Maintain clean decision logs across university scholarship teams.',
        },
      ],
      loginPrefix: 'University team',
      loginAccent: 'sign in.',
      loginSubtitle:
        'Sign in with your LPU employee ID or university email to open your desk.',
      identifierLabel: 'Employee ID or University Email',
      identifierPlaceholder: 'e.g. EMP-REV-104 or staff@lpu.in',
      allowRegister: false,
      quickHeading: 'Preview a campus staff workspace',
      quickAccounts: [
        { label: 'Rajeshwar Nair (Reviewer)', id: 'reviewer@lpu.in', pass: 'Reviewer@2026' },
        { label: 'Dr. Gurpreet Kaur (Committee)', id: 'committee@lpu.in', pass: 'Committee@2026' },
        { label: 'Vikramaditya Mehta (Admin)', id: 'admin@lpu.in', pass: 'Admin@2026' },
      ],
    },
    agency: {
      photo: '/assets/scholars-convocation.jpg',
      photoAlt: 'Lovely Professional University graduating scholars in convocation robes',
      eyebrow: 'Partner Trust',
      kicker: 'Philanthropy & CSR',
      heroWords: ['Every', 'grant,', 'accountable.'],
      heroItalicIndex: 2,
      stageDesc:
        'Publish clear scholarship criteria, verify scholar records, and follow educational impact in one trusted space.',
      journey: [
        {
          step: '01',
          tab: 'Sponsor',
          icon: 'upload',
          title: 'Set trust scholarship rules',
          text: 'Publish merit and household income guidelines for eligible scholars.',
        },
        {
          step: '02',
          tab: 'Verify',
          icon: 'review',
          title: 'Confirmed student records',
          text: 'Ensure every award reaches a university-verified scholar.',
        },
        {
          step: '03',
          tab: 'Impact',
          icon: 'award',
          title: 'Privacy-safe progress reports',
          text: 'Follow semester outcomes without handling raw student paperwork.',
        },
      ],
      loginPrefix: 'Partner trust',
      loginAccent: 'sign in.',
      registerPrefix: 'Onboard your',
      registerAccent: 'partner trust.',
      loginSubtitle:
        'Enter your organization email or sponsor reference code to open your workspace.',
      registerSubtitle:
        'Create a partner account to sponsor verified scholarships at LPU.',
      identifierLabel: 'Sponsor Code or Organization Email',
      identifierPlaceholder: 'e.g. CSR-402 or partner@foundation.org',
      regIdLabel: 'Organization Code',
      regIdPlaceholder: 'e.g. TRUST-510',
      regEmailPlaceholder: 'grants@foundation.org',
      allowRegister: true,
      quickHeading: 'Preview a partner trust workspace',
      quickAccounts: [
        { label: 'Meera Deshmukh (Tata Trusts Partner)', id: 'partner@tatatrusts.org', pass: 'Partner@2026' },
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
  const rawPortal = (params.get('portal') || (window.location.pathname.toLowerCase().includes('accept-invitation') ? 'staff' : 'student')).toLowerCase();
  const normalizedPortal =
    rawPortal === 'reviewer' || rawPortal === 'committee' || rawPortal === 'admin'
      ? 'staff'
      : rawPortal;
  const activePortal = PORTAL_CONTENT[normalizedPortal] ? normalizedPortal : 'student';
  const cfg = PORTAL_CONTENT[activePortal];

  function roleMatchesRequestedPortal(role, requested) {
    if (!requested || requested === 'login') return true;
    if (requested === 'staff') return role === 'reviewer' || role === 'committee' || role === 'admin';
    return role === requested;
  }

  const bodyData = document.body ? document.body.dataset : {};
  const isHybridProd = bodyData.hybridProd === 'true';
  const hasSSO = bodyData.hasSso === 'true';
  const defaultPublicSite = bodyData.publicSiteUrl && bodyData.publicSiteUrl !== '/' ? bodyData.publicSiteUrl : 'http://localhost:5173';
  const rawReturnTo = params.get('return_to') || '';
  const safeReturnTo =
    /^https?:\/\/localhost(:\d+)?$/i.test(rawReturnTo) ||
    /^https?:\/\/127\.0\.0\.1(:\d+)?$/i.test(rawReturnTo) ||
    /^https:\/\/([a-z0-9-]+\.)?certischolar\.company$/i.test(rawReturnTo)
      ? rawReturnTo
      : defaultPublicSite;

  function resolveModeFromPath() {
    const path = window.location.pathname.toLowerCase();
    if (path.includes('accept-invitation')) return 'invite';
    if (path.includes('forgot-password')) return 'forgot';
    if (path.includes('reset-password')) return 'reset';
    if (path.includes('register') && cfg.allowRegister) return 'register';
    return 'login';
  }

  let mode = resolveModeFromPath();
  let redirectTimer = null;
  let activeStepIndex = 0;
  let journeyInterval = null;

  const els = {
    brandHomeLink: document.getElementById('brand-home-link'),
    backPublicLink: document.getElementById('back-public-link'),
    portalStage: document.getElementById('portal-stage'),
    stagePhoto: document.getElementById('stage-photo'),
    stageEyebrowText: document.getElementById('stage-eyebrow-text'),
    stageKicker: document.getElementById('stage-kicker'),
    stageHeroHeadline: document.getElementById('stage-hero-headline'),
    stageDesc: document.getElementById('stage-desc'),
    journeyCard: document.getElementById('stage-journey-card'),
    journeyTabs: document.getElementById('journey-tabs'),
    journeyIcon: document.getElementById('journey-icon'),
    journeyCopy: document.getElementById('journey-copy'),
    journeyTitle: document.getElementById('journey-title'),
    journeyText: document.getElementById('journey-text'),
    authTabs: document.getElementById('auth-tabs'),
    staffOnlyBadge: document.getElementById('staff-only-badge'),
    recoveryBackBtn: document.getElementById('recovery-back-btn'),
    tabLogin: document.getElementById('tab-login'),
    tabRegister: document.getElementById('tab-register'),
    formHeader: document.getElementById('form-header'),
    headingPrefix: document.getElementById('heading-prefix'),
    headingAccent: document.getElementById('heading-accent'),
    headingSubtitle: document.getElementById('heading-subtitle'),
    authAlert: document.getElementById('auth-alert'),
    authAlertText: document.getElementById('auth-alert-text'),
    loginForm: document.getElementById('login-form'),
    loginIdentifierLabel: document.getElementById('login-identifier-label'),
    loginIdentifier: document.getElementById('login-identifier'),
    loginPassword: document.getElementById('login-password'),
    forgotOpenBtn: document.getElementById('forgot-open-btn'),
    loginRemember: document.getElementById('login-remember'),
    turnstileCard: document.getElementById('turnstile-card'),
    securityCheck: document.getElementById('security-check'),
    loginSubmit: document.getElementById('login-submit'),
    loginSubmitLabel: document.getElementById('login-submit-label'),
    hybridSsoBtn: document.getElementById('hybrid-sso-btn'),
    hybridSsoLabel: document.getElementById('hybrid-sso-label'),
    toggleLoginPass: document.getElementById('toggle-login-password'),
    quickToggleBtn: document.getElementById('quick-toggle-btn'),
    quickAccordion: document.getElementById('quick-accordion'),
    quickHeading: document.getElementById('quick-heading'),
    quickChips: document.getElementById('quick-chips'),
    registerForm: document.getElementById('register-form'),
    regName: document.getElementById('reg-name'),
    regIdLabel: document.getElementById('reg-id-label'),
    regId: document.getElementById('reg-id'),
    regEmail: document.getElementById('reg-email'),
    regPassword: document.getElementById('reg-password'),
    regStrengthBars: document.getElementById('reg-strength-bars'),
    regStrengthLabel: document.getElementById('reg-strength-label'),
    regConsent: document.getElementById('reg-consent'),
    regTurnstileCard: document.getElementById('reg-turnstile-card'),
    regSecurityCheck: document.getElementById('reg-security-check'),
    registerSubmit: document.getElementById('register-submit'),
    registerSubmitLabel: document.getElementById('register-submit-label'),
    toggleRegPass: document.getElementById('toggle-reg-password'),
    staffInviteOpenWrap: document.getElementById('staff-invite-open-wrap'),
    inviteOpenBtn: document.getElementById('invite-open-btn'),
    inviteForm: document.getElementById('invite-form'),
    inviteEmail: document.getElementById('invite-email'),
    inviteCode: document.getElementById('invite-code'),
    inviteName: document.getElementById('invite-name'),
    invitePassword: document.getElementById('invite-password'),
    toggleInvitePass: document.getElementById('toggle-invite-password'),
    inviteStrengthBars: document.getElementById('invite-strength-bars'),
    inviteStrengthLabel: document.getElementById('invite-strength-label'),
    inviteTurnstileCard: document.getElementById('invite-turnstile-card'),
    inviteSecurityCheck: document.getElementById('invite-security-check'),
    inviteSubmit: document.getElementById('invite-submit'),
    inviteSubmitLabel: document.getElementById('invite-submit-label'),
    forgotForm: document.getElementById('forgot-form'),
    forgotIdentifierLabel: document.getElementById('forgot-identifier-label'),
    forgotIdentifier: document.getElementById('forgot-identifier'),
    forgotTurnstileCard: document.getElementById('forgot-turnstile-card'),
    forgotSecurityCheck: document.getElementById('forgot-security-check'),
    forgotSubmit: document.getElementById('forgot-submit'),
    forgotSubmitLabel: document.getElementById('forgot-submit-label'),
    gotoResetBtn: document.getElementById('goto-reset-btn'),
    resetForm: document.getElementById('reset-form'),
    resetCodeBanner: document.getElementById('reset-code-banner'),
    resetCodeHint: document.getElementById('reset-code-hint'),
    resetCodeValue: document.getElementById('reset-code-value'),
    fillResetCodeBtn: document.getElementById('fill-reset-code-btn'),
    resetIdentifierWrap: document.getElementById('reset-identifier-wrap'),
    resetIdentifier: document.getElementById('reset-identifier'),
    resetCode: document.getElementById('reset-code'),
    resendResetBtn: document.getElementById('resend-reset-btn'),
    resetPassword: document.getElementById('reset-password'),
    resetConfirm: document.getElementById('reset-confirm'),
    toggleResetPassword: document.getElementById('toggle-reset-password'),
    toggleResetConfirm: document.getElementById('toggle-reset-confirm'),
    resetStrengthBars: document.getElementById('reset-strength-bars'),
    resetStrengthLabel: document.getElementById('reset-strength-label'),
    resetSubmit: document.getElementById('reset-submit'),
    resetSubmitLabel: document.getElementById('reset-submit-label'),
    resetSuccessPanel: document.getElementById('reset-success-panel'),
    resetToLoginBtn: document.getElementById('reset-to-login-btn'),
    handoffPanel: document.getElementById('handoff-panel'),
    handoffFirstName: document.getElementById('handoff-first-name'),
    handoffUserName: document.getElementById('handoff-user-name'),
    handoffRole: document.getElementById('handoff-role'),
    handoffDestination: document.getElementById('handoff-destination'),
    handoffProgress: document.getElementById('handoff-progress'),
    handoffNowLink: document.getElementById('handoff-now-link'),
    handoffSignout: document.getElementById('handoff-signout'),
  };

  function escapeHtml(str) {
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  /* Populate portal-specific story & navigation links */
  els.brandHomeLink.href = safeReturnTo;
  els.backPublicLink.href = safeReturnTo;

  els.stagePhoto.src = cfg.photo;
  els.stagePhoto.alt = cfg.photoAlt;
  els.stageEyebrowText.textContent = cfg.eyebrow;
  els.stageKicker.textContent = cfg.kicker;
  els.stageDesc.textContent = cfg.stageDesc;

  els.stageHeroHeadline.innerHTML = cfg.heroWords
    .map(function (word, idx) {
      if (idx === cfg.heroItalicIndex) {
        return '<em class="cs-word">' + escapeHtml(word) + '</em>';
      }
      return '<span class="cs-word">' + escapeHtml(word) + '</span>';
    })
    .join('');

  els.loginIdentifierLabel.textContent = cfg.identifierLabel;
  els.loginIdentifier.placeholder = cfg.identifierPlaceholder;
  els.forgotIdentifierLabel.textContent = cfg.identifierLabel;
  els.forgotIdentifier.placeholder = cfg.identifierPlaceholder;
  els.resetIdentifier.placeholder = cfg.identifierPlaceholder;
  if (els.quickHeading) {
    els.quickHeading.textContent = cfg.quickHeading;
  }

  if (cfg.allowRegister) {
    els.regIdLabel.textContent = cfg.regIdLabel;
    els.regId.placeholder = cfg.regIdPlaceholder;
    els.regEmail.placeholder = cfg.regEmailPlaceholder;
  } else {
    els.authTabs.classList.add('cs-hidden');
    els.staffOnlyBadge.classList.remove('cs-hidden');
    if (els.staffInviteOpenWrap) {
      els.staffInviteOpenWrap.classList.remove('cs-hidden');
    }
  }

  /* Interactive Liquid Glass Journey Strip with stable DOM buttons and gliding thumb */
  function buildJourneyTabs() {
    const thumb = els.journeyTabs.querySelector('.cs-journey-thumb');
    els.journeyTabs.innerHTML = '';
    if (thumb) els.journeyTabs.appendChild(thumb);

    cfg.journey.forEach(function (item, index) {
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = 'cs-journey-tab';
      btn.setAttribute('role', 'tab');
      btn.setAttribute('aria-selected', String(index === activeStepIndex));
      btn.setAttribute('data-step-index', String(index));

      const dot = document.createElement('span');
      dot.className = 'cs-journey-dot';
      dot.setAttribute('aria-hidden', 'true');

      const label = document.createElement('span');
      label.textContent = item.tab;

      btn.append(dot, label);
      els.journeyTabs.appendChild(btn);
    });
  }

  function updateJourneyTabsState() {
    els.journeyTabs.setAttribute('data-step', String(activeStepIndex));
    const buttons = els.journeyTabs.querySelectorAll('.cs-journey-tab');
    buttons.forEach(function (btn, index) {
      btn.setAttribute('aria-selected', String(index === activeStepIndex));
    });
  }

  function selectJourneyStep(index, animateSwap) {
    activeStepIndex = index % cfg.journey.length;
    const item = cfg.journey[activeStepIndex];
    updateJourneyTabsState();

    if (!animateSwap) {
      els.journeyIcon.innerHTML = ICONS[item.icon] || ICONS.upload;
      els.journeyTitle.textContent = item.title;
      els.journeyText.textContent = item.text;
      return;
    }

    els.journeyCopy.classList.add('is-swapping');
    setTimeout(function () {
      els.journeyIcon.innerHTML = ICONS[item.icon] || ICONS.upload;
      els.journeyTitle.textContent = item.title;
      els.journeyText.textContent = item.text;
      els.journeyCopy.classList.remove('is-swapping');
    }, 170);
  }

  function startJourneyCycle() {
    if (journeyInterval) clearInterval(journeyInterval);
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
    journeyInterval = setInterval(function () {
      const pausedByHover = els.portalStage && els.portalStage.matches(':hover');
      const pausedByFocus = els.journeyTabs && els.journeyTabs.contains(document.activeElement);
      if (pausedByHover || pausedByFocus) return;
      selectJourneyStep(activeStepIndex + 1, true);
    }, 4600);
  }

  buildJourneyTabs();
  selectJourneyStep(0, false);
  startJourneyCycle();

  els.journeyTabs.addEventListener('click', function (e) {
    const btn = e.target.closest('[data-step-index]');
    if (!btn) return;
    const idx = Number(btn.getAttribute('data-step-index'));
    selectJourneyStep(idx, true);
    startJourneyCycle();
  });

  els.journeyTabs.addEventListener('keydown', function (e) {
    const keys = ['ArrowRight', 'ArrowLeft', 'Home', 'End'];
    if (!keys.includes(e.key)) return;
    e.preventDefault();
    const total = cfg.journey.length;
    let next = activeStepIndex;
    if (e.key === 'ArrowRight') next = (activeStepIndex + 1) % total;
    if (e.key === 'ArrowLeft') next = (activeStepIndex - 1 + total) % total;
    if (e.key === 'Home') next = 0;
    if (e.key === 'End') next = total - 1;
    selectJourneyStep(next, true);
    startJourneyCycle();
    const nextBtn = els.journeyTabs.querySelector('[data-step-index="' + next + '"]');
    if (nextBtn) nextBtn.focus();
  });

  /* 60fps pointer spotlight + 3D perspective card tilt */
  const prefersReduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const finePointer = window.matchMedia('(pointer: fine)').matches;

  if (!prefersReduced && finePointer && els.portalStage) {
    let targetMx = 50;
    let targetMy = 30;
    let currentMx = 50;
    let currentMy = 30;
    let rafActive = false;

    function tickSpotlight() {
      currentMx += (targetMx - currentMx) * 0.14;
      currentMy += (targetMy - currentMy) * 0.14;
      els.portalStage.style.setProperty('--mx', currentMx.toFixed(1) + '%');
      els.portalStage.style.setProperty('--my', currentMy.toFixed(1) + '%');

      if (Math.abs(targetMx - currentMx) > 0.15 || Math.abs(targetMy - currentMy) > 0.15) {
        requestAnimationFrame(tickSpotlight);
      } else {
        rafActive = false;
      }
    }

    els.portalStage.addEventListener('pointermove', function (e) {
      const rect = els.portalStage.getBoundingClientRect();
      targetMx = ((e.clientX - rect.left) / rect.width) * 100;
      targetMy = ((e.clientY - rect.top) / rect.height) * 100;
      if (!rafActive) {
        rafActive = true;
        requestAnimationFrame(tickSpotlight);
      }
    });
  }

  if (!prefersReduced && finePointer && els.journeyCard) {
    els.journeyCard.addEventListener('pointermove', function (e) {
      const rect = els.journeyCard.getBoundingClientRect();
      const px = (e.clientX - rect.left) / rect.width;
      const py = (e.clientY - rect.top) / rect.height;
      const rx = ((0.5 - py) * 4.5).toFixed(2) + 'deg';
      const ry = ((px - 0.5) * 4.5).toFixed(2) + 'deg';
      els.journeyCard.style.setProperty('--rx', rx);
      els.journeyCard.style.setProperty('--ry', ry);
      els.journeyCard.style.setProperty('--gx', (px * 100).toFixed(1) + '%');
      els.journeyCard.style.setProperty('--gy', (py * 100).toFixed(1) + '%');
    });

    els.journeyCard.addEventListener('pointerleave', function () {
      els.journeyCard.style.setProperty('--rx', '0deg');
      els.journeyCard.style.setProperty('--ry', '0deg');
    });
  }

  /* Quick Sample Profile Drawer (preview mode only) */
  if (els.quickChips && els.quickToggleBtn && els.quickAccordion) {
    els.quickChips.innerHTML = cfg.quickAccounts
      .map(function (acct, index) {
        return (
          '<button type="button" class="cs-chip" data-quick-index="' +
          index +
          '"><span class="cs-chip-dot" aria-hidden="true"></span><span>' +
          escapeHtml(acct.label) +
          '</span></button>'
        );
      })
      .join('');

    els.quickToggleBtn.addEventListener('click', function () {
      const isOpen = els.quickAccordion.getAttribute('data-open') === 'true';
      const nextOpen = !isOpen;
      els.quickAccordion.setAttribute('data-open', String(nextOpen));
      els.quickAccordion.setAttribute('aria-hidden', String(!nextOpen));
      els.quickAccordion.inert = !nextOpen;
      els.quickToggleBtn.setAttribute('aria-expanded', String(nextOpen));
    });

    els.quickChips.addEventListener('click', function (e) {
      const btn = e.target.closest('[data-quick-index]');
      if (!btn) return;
      const acct = cfg.quickAccounts[Number(btn.getAttribute('data-quick-index'))];
      if (!acct) return;
      els.loginIdentifier.value = acct.id;
      els.loginPassword.value = acct.pass;
      clearAlert();
      submitLogin(true);
    });
  }

  function showAlert(msg) {
    els.authAlertText.textContent = msg;
    els.authAlert.classList.remove('cs-hidden');
  }

  function clearAlert() {
    els.authAlert.classList.add('cs-hidden');
    els.authAlertText.textContent = '';
  }

  function setMode(nextMode, pushHistory) {
    if (nextMode === 'register' && !cfg.allowRegister) nextMode = 'login';
    mode = nextMode;
    clearAlert();

    const isLogin = mode === 'login';
    const isReg = mode === 'register';
    const isInvite = mode === 'invite';
    const isForgot = mode === 'forgot';
    const isReset = mode === 'reset';
    const isResetSuccess = mode === 'reset-success';
    const isRecovery = isInvite || isForgot || isReset || isResetSuccess;

    els.authTabs.classList.toggle('cs-hidden', isRecovery || !cfg.allowRegister);
    els.staffOnlyBadge.classList.toggle('cs-hidden', isRecovery || cfg.allowRegister);
    els.recoveryBackBtn.classList.toggle('cs-hidden', !isRecovery);

    els.authTabs.setAttribute('data-active', isReg ? 'register' : 'login');
    els.tabLogin.setAttribute('aria-selected', String(isLogin));
    els.tabRegister.setAttribute('aria-selected', String(isReg));

    els.formHeader.classList.toggle('cs-hidden', isResetSuccess);
    els.loginForm.classList.toggle('cs-hidden', !isLogin);
    els.registerForm.classList.toggle('cs-hidden', !isReg);
    if (els.inviteForm) els.inviteForm.classList.toggle('cs-hidden', !isInvite);
    els.forgotForm.classList.toggle('cs-hidden', !isForgot);
    els.resetForm.classList.toggle('cs-hidden', !isReset);
    els.resetSuccessPanel.classList.toggle('cs-hidden', !isResetSuccess);

    if (isInvite) {
      if (els.inviteEmail && !els.inviteEmail.value && params.get('email')) {
        els.inviteEmail.value = params.get('email').trim();
      }
      if (els.inviteCode && !els.inviteCode.value && params.get('code')) {
        els.inviteCode.value = params.get('code').trim().toUpperCase();
      }
      els.headingPrefix.textContent = 'Activate your';
      els.headingAccent.textContent = 'staff invite.';
      els.headingSubtitle.textContent =
        'Confirm your invited email, verification code, and password to open your campus desk.';
      document.title = 'CertiScholar Activate Staff Invite | Lovely Professional University';
    } else if (isForgot) {
      if (!els.forgotIdentifier.value && els.loginIdentifier.value.trim()) {
        els.forgotIdentifier.value = els.loginIdentifier.value.trim();
      }
      els.headingPrefix.textContent = 'Recover your';
      els.headingAccent.textContent = 'password.';
      els.headingSubtitle.textContent =
        'Enter your registration number or university email to get a 6-digit recovery code.';
      document.title = 'CertiScholar Recover Password | Lovely Professional University';
    } else if (isReset) {
      const knownId = els.resetIdentifier.value.trim() || els.forgotIdentifier.value.trim();
      els.resetIdentifierWrap.classList.toggle('cs-hidden', Boolean(knownId));
      els.headingPrefix.textContent = 'Create a new';
      els.headingAccent.textContent = 'password.';
      els.headingSubtitle.textContent =
        'Enter your recovery code and choose a strong password for your account.';
      document.title = 'CertiScholar Reset Password | Lovely Professional University';
    } else if (isResetSuccess) {
      document.title = 'CertiScholar Password Updated | Lovely Professional University';
    } else if (isReg) {
      els.headingPrefix.textContent = cfg.registerPrefix;
      els.headingAccent.textContent = cfg.registerAccent;
      els.headingSubtitle.textContent = cfg.registerSubtitle;
      document.title = 'CertiScholar Create Account | Lovely Professional University';
    } else {
      els.headingPrefix.textContent = cfg.loginPrefix;
      els.headingAccent.textContent = cfg.loginAccent;
      els.headingSubtitle.textContent = cfg.loginSubtitle;
      document.title = 'CertiScholar Sign In | Lovely Professional University';
    }

    if (pushHistory) {
      const nextUrl = new URL(window.location.href);
      const paths = {
        login: '/login',
        register: '/register',
        invite: '/accept-invitation',
        forgot: '/forgot-password',
        reset: '/reset-password',
        'reset-success': '/reset-password',
      };
      nextUrl.pathname = paths[mode] || '/login';
      window.history.pushState(null, '', nextUrl.toString());
    }

    ensureVisibleTurnstile();
  }

  els.tabLogin.addEventListener('click', function () {
    setMode('login', true);
  });

  els.tabRegister.addEventListener('click', function () {
    setMode('register', true);
  });

  els.forgotOpenBtn.addEventListener('click', function () {
    setMode('forgot', true);
  });

  if (els.inviteOpenBtn) {
    els.inviteOpenBtn.addEventListener('click', function () {
      setMode('invite', true);
    });
  }

  els.recoveryBackBtn.addEventListener('click', function () {
    setMode('login', true);
  });

  els.gotoResetBtn.addEventListener('click', function () {
    if (els.forgotIdentifier.value.trim()) {
      els.resetIdentifier.value = els.forgotIdentifier.value.trim();
    }
    els.resetCodeBanner.classList.add('cs-hidden');
    setMode('reset', true);
  });

  els.resendResetBtn.addEventListener('click', function () {
    setMode('forgot', true);
  });

  els.fillResetCodeBtn.addEventListener('click', function () {
    els.resetCode.value = els.resetCodeValue.textContent.trim();
    els.resetPassword.focus();
  });

  els.resetToLoginBtn.addEventListener('click', function () {
    const recoveredId = els.resetIdentifier.value.trim() || els.forgotIdentifier.value.trim();
    if (recoveredId) els.loginIdentifier.value = recoveredId;
    els.loginPassword.value = '';
    setMode('login', true);
    els.loginPassword.focus();
  });

  window.addEventListener('popstate', function () {
    setMode(resolveModeFromPath(), false);
  });

  function wirePasswordToggle(btn, input) {
    btn.innerHTML = ICONS.eye;
    btn.addEventListener('click', function () {
      const showing = input.type === 'text';
      input.type = showing ? 'password' : 'text';
      btn.innerHTML = showing ? ICONS.eye : ICONS.eyeOff;
      btn.setAttribute('aria-pressed', String(!showing));
      btn.setAttribute('aria-label', showing ? 'Show password' : 'Hide password');
    });
  }

  wirePasswordToggle(els.toggleLoginPass, els.loginPassword);
  wirePasswordToggle(els.toggleRegPass, els.regPassword);
  if (els.toggleInvitePass && els.invitePassword) {
    wirePasswordToggle(els.toggleInvitePass, els.invitePassword);
  }
  wirePasswordToggle(els.toggleResetPassword, els.resetPassword);
  wirePasswordToggle(els.toggleResetConfirm, els.resetConfirm);

  function wirePasswordStrength(input, bars, label) {
    input.addEventListener('input', function () {
      const val = input.value;
      if (!val) {
        bars.setAttribute('data-score', '0');
        label.textContent = 'Min 8 characters';
        return;
      }
      let score = 1;
      if (val.length >= 8 && /[0-9]/.test(val) && /[a-zA-Z]/.test(val)) score = 2;
      if (val.length >= 10 && /[^a-zA-Z0-9]/.test(val) && /[A-Z]/.test(val)) score = 3;
      const labels = ['', 'Needs more', 'Good', 'Strong'];
      bars.setAttribute('data-score', String(score));
      label.textContent = labels[score];
    });
  }

  wirePasswordStrength(els.regPassword, els.regStrengthBars, els.regStrengthLabel);
  if (els.invitePassword && els.inviteStrengthBars && els.inviteStrengthLabel) {
    wirePasswordStrength(els.invitePassword, els.inviteStrengthBars, els.inviteStrengthLabel);
  }
  wirePasswordStrength(els.resetPassword, els.resetStrengthBars, els.resetStrengthLabel);

  function setButtonLoading(btn, labelEl, isLoading, busyText, idleText) {
    btn.disabled = isLoading;
    const roll = btn.querySelector('.cs-btn-roll-inner');
    const spans = roll ? roll.querySelectorAll('span') : [];
    const targetText = isLoading ? busyText : idleText;

    if (labelEl) labelEl.textContent = targetText;
    spans.forEach(function (sp) {
      sp.textContent = targetText;
    });

    if (isLoading) {
      if (!btn.querySelector('.cs-spinner')) {
        const sp = document.createElement('span');
        sp.className = 'cs-spinner';
        sp.setAttribute('aria-hidden', 'true');
        btn.prepend(sp);
      }
    } else {
      const sp = btn.querySelector('.cs-spinner');
      if (sp) sp.remove();
    }
  }

  function showAuthenticatedHandoff(data) {
    els.authTabs.classList.add('cs-hidden');
    els.staffOnlyBadge.classList.add('cs-hidden');
    els.formHeader.classList.add('cs-hidden');
    els.loginForm.classList.add('cs-hidden');
    els.registerForm.classList.add('cs-hidden');
    if (els.inviteForm) els.inviteForm.classList.add('cs-hidden');
    clearAlert();

    const user = data.user || {};
    const roleKey = user.primary_role || 'student';
    const roleLabel = ROLE_LABELS[roleKey] || roleKey;
    const workspaceName = WORKSPACE_NAMES[roleKey] || 'CertiScholar Portal';
    const fullName = user.name || user.email || 'scholar';
    const firstName = fullName.split(/\s+/)[0];
    const targetUrl = data.redirect_url || data.portal_base || '/';

    els.handoffFirstName.textContent = firstName.toLowerCase() + '.';
    els.handoffUserName.textContent = fullName + (user.reg_id ? ' (' + user.reg_id + ')' : '');
    els.handoffRole.textContent = roleLabel;
    els.handoffDestination.textContent = workspaceName;
    els.handoffNowLink.href = targetUrl;

    els.handoffProgress.style.animation = 'none';
    void els.handoffProgress.offsetWidth;
    els.handoffProgress.style.animation = '';

    els.handoffPanel.classList.remove('cs-hidden');

    if (redirectTimer) clearTimeout(redirectTimer);
    redirectTimer = setTimeout(function () {
      window.location.assign(targetUrl);
    }, 1050);
  }

  els.handoffSignout.addEventListener('click', async function () {
    if (redirectTimer) clearTimeout(redirectTimer);
    try {
      await fetch('/v1/auth/logout', { method: 'POST', credentials: 'include' });
    } catch (_) {
      // Ignore network reset failures
    }
    setButtonLoading(els.loginSubmit, els.loginSubmitLabel, false, 'Verifying details...', 'Sign In & Continue');
    setButtonLoading(els.registerSubmit, els.registerSubmitLabel, false, 'Creating account...', 'Create Account');
    els.handoffPanel.classList.add('cs-hidden');
    els.formHeader.classList.remove('cs-hidden');
    if (cfg.allowRegister) {
      els.authTabs.classList.remove('cs-hidden');
    } else {
      els.staffOnlyBadge.classList.remove('cs-hidden');
    }
    setMode('login', false);
  });

  const turnstileState = {
    scriptLoaded: false,
    scriptLoading: false,
    login: { widget: undefined, token: '', ready: false },
    register: { widget: undefined, token: '', ready: false },
    invite: { widget: undefined, token: '', ready: false },
    forgot: { widget: undefined, token: '', ready: false },
  };

  function mountTurnstileSlot(slot, card, action, state) {
    if (!slot || !slot.dataset.sitekey || state.widget !== undefined) return;
    if (!window.turnstile || typeof window.turnstile.render !== 'function') return;
    state.ready = true;
    state.widget = window.turnstile.render(slot, {
      sitekey: slot.dataset.sitekey,
      action: action,
      theme: 'light',
      size: slot.clientWidth < 300 ? 'compact' : 'flexible',
      'response-field': false,
      callback: function (tok) {
        state.token = tok || '';
        if (card) card.classList.add('is-ready');
      },
      'expired-callback': function () {
        state.token = '';
        if (card) card.classList.remove('is-ready');
      },
      'error-callback': function () {
        state.token = '';
        if (card) card.classList.remove('is-ready');
      },
    });
  }

  function ensureVisibleTurnstile() {
    if (!turnstileState.scriptLoaded) {
      if (turnstileState.scriptLoading) return;
      if (!els.securityCheck && !els.regSecurityCheck && !els.inviteSecurityCheck && !els.forgotSecurityCheck) return;
      turnstileState.scriptLoading = true;
      const script = document.createElement('script');
      script.src = 'https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit';
      script.onload = function () {
        turnstileState.scriptLoaded = true;
        turnstileState.scriptLoading = false;
        ensureVisibleTurnstile();
      };
      script.onerror = function () {
        turnstileState.scriptLoading = false;
        if (els.turnstileCard) els.turnstileCard.classList.add('cs-hidden');
        if (els.regTurnstileCard) els.regTurnstileCard.classList.add('cs-hidden');
        if (els.inviteTurnstileCard) els.inviteTurnstileCard.classList.add('cs-hidden');
        if (els.forgotTurnstileCard) els.forgotTurnstileCard.classList.add('cs-hidden');
      };
      document.head.appendChild(script);
      return;
    }

    if (mode === 'register') {
      mountTurnstileSlot(els.regSecurityCheck, els.regTurnstileCard, 'register', turnstileState.register);
    } else if (mode === 'invite') {
      mountTurnstileSlot(els.inviteSecurityCheck, els.inviteTurnstileCard, 'accept_invitation', turnstileState.invite);
    } else if (mode === 'forgot') {
      mountTurnstileSlot(els.forgotSecurityCheck, els.forgotTurnstileCard, 'forgot_password', turnstileState.forgot);
    } else if (mode === 'login') {
      mountTurnstileSlot(els.securityCheck, els.turnstileCard, 'login', turnstileState.login);
    }
  }

  async function submitLogin(skipTurnstileCheck) {
    clearAlert();
    const identifier = els.loginIdentifier.value.trim();
    const password = els.loginPassword.value;
    if (!identifier || !password) {
      showAlert('Please enter your registration number or email and password.');
      return;
    }
    if (!skipTurnstileCheck && turnstileState.login.ready && !turnstileState.login.token) {
      showAlert('Please complete the quick security check above before signing in.');
      return;
    }

    setButtonLoading(els.loginSubmit, els.loginSubmitLabel, true, 'Verifying details...', 'Sign In & Continue');
    try {
      const res = await fetch('/v1/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          identifier: identifier,
          password: password,
          portal_hint: activePortal,
          remember: els.loginRemember.checked,
          turnstile_token: turnstileState.login.token,
        }),
      });
      const data = await res.json();
      if (!res.ok) {
        showAlert(data.error || 'Those details did not match our university records. Please check your ID and password.');
        setButtonLoading(els.loginSubmit, els.loginSubmitLabel, false, 'Verifying details...', 'Sign In & Continue');
        if (window.turnstile && turnstileState.login.widget !== undefined) {
          turnstileState.login.token = '';
          window.turnstile.reset(turnstileState.login.widget);
        }
        return;
      }
      showAuthenticatedHandoff(data);
    } catch (_) {
      showAlert('We could not complete sign-in right now. Please check your connection and try again.');
      setButtonLoading(els.loginSubmit, els.loginSubmitLabel, false, 'Verifying details...', 'Sign In & Continue');
    }
  }

  els.loginForm.addEventListener('submit', function (e) {
    e.preventDefault();
    submitLogin(false);
  });

  els.registerForm.addEventListener('submit', async function (e) {
    e.preventDefault();
    clearAlert();

    const name = els.regName.value.trim();
    const regId = els.regId.value.trim();
    const email = els.regEmail.value.trim();
    const password = els.regPassword.value;
    const consent = els.regConsent.checked;

    if (!name || !email || password.length < 8) {
      showAlert('Enter your full name, a valid email address, and a password of at least 8 characters.');
      return;
    }
    if (!consent) {
      showAlert('Please tick the privacy consent box so we can create your scholarship account.');
      return;
    }
    if (turnstileState.register.ready && !turnstileState.register.token) {
      showAlert('Please complete the quick security check above before creating your account.');
      return;
    }

    setButtonLoading(els.registerSubmit, els.registerSubmitLabel, true, 'Creating account...', 'Create Account');
    try {
      const res = await fetch('/v1/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({
          name: name,
          reg_id: regId,
          email: email,
          password: password,
          portal_hint: activePortal,
          dpdp_consent: consent,
          turnstile_token: turnstileState.register.token,
        }),
      });
      const data = await res.json();
      if (!res.ok) {
        showAlert(data.error || 'Could not create your account. Please verify your details and try again.');
        setButtonLoading(els.registerSubmit, els.registerSubmitLabel, false, 'Creating account...', 'Create Account');
        if (window.turnstile && turnstileState.register.widget !== undefined) {
          turnstileState.register.token = '';
          window.turnstile.reset(turnstileState.register.widget);
        }
        return;
      }
      showAuthenticatedHandoff(data);
    } catch (_) {
      showAlert('We could not complete registration right now. Please check your connection and try again.');
      setButtonLoading(els.registerSubmit, els.registerSubmitLabel, false, 'Creating account...', 'Create Account');
    }
  });

  if (els.inviteForm) {
    els.inviteForm.addEventListener('submit', async function (e) {
      e.preventDefault();
      clearAlert();

      const email = els.inviteEmail.value.trim().toLowerCase();
      const inviteCode = els.inviteCode ? els.inviteCode.value.trim().toUpperCase() : '';
      const name = els.inviteName.value.trim();
      const password = els.invitePassword.value;

      if (!email || !inviteCode || !name || password.length < 8) {
        showAlert('Enter your invited university email, verification code, full name, and a password of at least 8 characters.');
        return;
      }
      if (turnstileState.invite.ready && !turnstileState.invite.token) {
        showAlert('Please complete the security check above before activating your staff account.');
        return;
      }

      setButtonLoading(
        els.inviteSubmit,
        els.inviteSubmitLabel,
        true,
        'Activating account...',
        'Activate Staff Account'
      );
      try {
        const res = await fetch('/v1/auth/accept-invitation', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          credentials: 'include',
          body: JSON.stringify({
            email: email,
            invite_code: inviteCode,
            name: name,
            password: password,
            turnstile_token: turnstileState.invite.token,
          }),
        });
        const data = await res.json();
        setButtonLoading(
          els.inviteSubmit,
          els.inviteSubmitLabel,
          false,
          'Activating account...',
          'Activate Staff Account'
        );
        if (!res.ok) {
          showAlert(data.error || 'Could not activate your staff invitation. Verify that your email has an active invite.');
          if (window.turnstile && turnstileState.invite.widget !== undefined) {
            turnstileState.invite.token = '';
            window.turnstile.reset(turnstileState.invite.widget);
          }
          return;
        }
        if (data.activated && !data.redirect_url) {
          els.loginIdentifier.value = email;
          setMode('login', true);
          showAlert(data.message || 'Staff invitation activated. Please sign in with University SSO.');
          return;
        }
        showAuthenticatedHandoff(data);
      } catch (_) {
        showAlert('Could not activate your invitation right now. Please check your connection and try again.');
        setButtonLoading(
          els.inviteSubmit,
          els.inviteSubmitLabel,
          false,
          'Activating account...',
          'Activate Staff Account'
        );
      }
    });
  }

  els.forgotForm.addEventListener('submit', async function (e) {
    e.preventDefault();
    clearAlert();

    const identifier = els.forgotIdentifier.value.trim();
    if (!identifier) {
      showAlert('Please enter your registration number or university email.');
      return;
    }
    if (turnstileState.forgot.ready && !turnstileState.forgot.token) {
      showAlert('Please complete the quick security check above before sending a recovery code.');
      return;
    }

    setButtonLoading(els.forgotSubmit, els.forgotSubmitLabel, true, 'Sending code...', 'Send Recovery Code');
    try {
      const res = await fetch('/v1/auth/password/forgot', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          identifier: identifier,
          turnstile_token: turnstileState.forgot.token,
        }),
      });
      const data = await res.json();
      setButtonLoading(els.forgotSubmit, els.forgotSubmitLabel, false, 'Sending code...', 'Send Recovery Code');
      if (!res.ok) {
        showAlert(data.error || 'Could not start password recovery. Please check your details.');
        if (window.turnstile && turnstileState.forgot.widget !== undefined) {
          turnstileState.forgot.token = '';
          window.turnstile.reset(turnstileState.forgot.widget);
        }
        return;
      }

      els.resetIdentifier.value = identifier;
      els.resetCode.value = '';
      els.resetPassword.value = '';
      els.resetConfirm.value = '';
      if (data.dev_preview_code) {
        els.resetCodeHint.textContent = data.masked_email
          ? 'Recovery code for ' + data.masked_email
          : 'Local preview recovery code';
        els.resetCodeValue.textContent = data.dev_preview_code;
        els.resetCodeBanner.classList.remove('cs-hidden');
      } else {
        els.resetCodeBanner.classList.add('cs-hidden');
      }
      setMode('reset', true);
    } catch (_) {
      showAlert('Could not start password recovery right now. Please try again.');
      setButtonLoading(els.forgotSubmit, els.forgotSubmitLabel, false, 'Sending code...', 'Send Recovery Code');
    }
  });

  els.resetForm.addEventListener('submit', async function (e) {
    e.preventDefault();
    clearAlert();

    const identifier = (els.resetIdentifier.value || els.forgotIdentifier.value).trim();
    const code = els.resetCode.value.trim();
    const newPassword = els.resetPassword.value;
    const confirmPassword = els.resetConfirm.value;

    if (!identifier) {
      showAlert('Enter your registration number or university email.');
      return;
    }
    if (!/^\d{6}$/.test(code)) {
      showAlert('Enter the 6-digit recovery code.');
      return;
    }
    if (newPassword.length < 8) {
      showAlert('Choose a new password of at least 8 characters.');
      return;
    }
    if (newPassword !== confirmPassword) {
      showAlert('The two passwords do not match. Please check and try again.');
      return;
    }

    setButtonLoading(els.resetSubmit, els.resetSubmitLabel, true, 'Updating password...', 'Update Password');
    try {
      const res = await fetch('/v1/auth/password/reset', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          identifier: identifier,
          code: code,
          new_password: newPassword,
        }),
      });
      const data = await res.json();
      setButtonLoading(els.resetSubmit, els.resetSubmitLabel, false, 'Updating password...', 'Update Password');
      if (!res.ok) {
        showAlert(data.error || 'That recovery code is invalid or expired.');
        return;
      }
      setMode('reset-success', true);
    } catch (_) {
      showAlert('Could not update your password right now. Please try again.');
      setButtonLoading(els.resetSubmit, els.resetSubmitLabel, false, 'Updating password...', 'Update Password');
    }
  });

  if (els.hybridSsoBtn && hasSSO) {
    els.hybridSsoBtn.addEventListener('click', async function () {
      clearAlert();
      if (turnstileState.login.ready && !turnstileState.login.token) {
        showAlert('Please complete the security check above before continuing with single sign-on.');
        return;
      }
      els.hybridSsoBtn.disabled = true;
      try {
        const res = await fetch('/v1/auth/oidc/start', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          credentials: 'include',
          body: JSON.stringify({
            turnstile_token: turnstileState.login.token,
            portal: params.get('portal') ? rawPortal : '',
          }),
        });
        const data = await res.json();
        if (!res.ok || !data.authorization_url) {
          showAlert(data.error || 'Could not start single sign-on right now.');
          els.hybridSsoBtn.disabled = false;
          if (window.turnstile && turnstileState.login.widget !== undefined) {
            turnstileState.login.token = '';
            window.turnstile.reset(turnstileState.login.widget);
          }
          return;
        }
        window.location.assign(data.authorization_url);
      } catch (_) {
        showAlert('Could not reach single sign-on right now. Try again.');
        els.hybridSsoBtn.disabled = false;
      }
    });
  }

  if (mode === 'reset') {
    const emailParam = params.get('email');
    const codeParam = params.get('code');
    if (emailParam) els.resetIdentifier.value = emailParam.trim();
    if (codeParam) els.resetCode.value = codeParam.trim();
  }

  setMode(mode, false);

  if (isHybridProd && mode === 'login') {
    const signinErr = params.get('signin');
    const explicitPortal = params.get('portal') ? rawPortal : '';
    if (signinErr === 'failed') {
      showAlert(
        activePortal === 'staff'
          ? 'Could not complete SSO sign-in. Sign in with your seeded pilot staff account above or use an institutional SSO account linked with staff MFA.'
          : 'We could not verify that institutional sign-in. You can try again or use your email and password.'
      );
    } else if (signinErr === 'unavailable') {
      showAlert('The sign-in service is temporarily unavailable. Please try again.');
    } else {
      fetch('/v1/auth/session', { credentials: 'include' })
        .then(function (r) {
          return r.ok ? r.json() : null;
        })
        .then(function (data) {
          if (data && data.authenticated && data.user && roleMatchesRequestedPortal(data.user.primary_role, explicitPortal)) {
            showAuthenticatedHandoff(data);
          }
        })
        .catch(function () {});
    }
  }
})();
