function usageEvidence(target, account, organization, email, step, prior) {
  const state = (Status) => ({ Status });
  const expected = new URL(target);
  if (
    window.top !== window ||
    location.origin !== expected.origin ||
    location.pathname.replace(/\/$/, "") !== expected.pathname
  ) {
    return state(location.href === "about:blank" ? "loading" : "login");
  }
  if (
    /just a moment|um momento|verificando|security verification|attention required/i.test(
      document.title,
    )
  )
    return state("challenge");
  if (!document.body || document.readyState === "loading")
    return state("loading");
  const visible = (element) =>
    element.getClientRects().length > 0 &&
    getComputedStyle(element).visibility === "visible";
  const nodes = (root, selector) =>
    Array.from(root.querySelectorAll(selector)).filter(visible);
  if (
    nodes(
      document,
      'input[type=password],input[autocomplete=one-time-code],iframe[src*="challenges.cloudflare.com"],iframe[src*="captcha"]',
    ).length
  )
    return state("login");
  const paths = performance.getEntriesByType("resource").flatMap((entry) => {
    try {
      const link = new URL(entry.name);
      return link.origin === expected.origin ? [link.pathname.split("/")] : [];
    } catch {
      return [];
    }
  });
  const accountLabels = nodes(
    document,
    'header,nav,[data-testid*="account"],[data-testid*="profile"],[aria-label*="account" i],aside',
  )
    .map((el) =>
      [
        el.innerText,
        el.getAttribute("aria-label"),
        el.getAttribute("title"),
      ].join(" "),
    )
    .join(" ");
  const addresses = new Set(
    (accountLabels.match(/[\w.+-]+@[\w.-]+\.[a-z]{2,}/gi) || []).map((s) =>
      s.toLowerCase(),
    ),
  );
  const orgs = new Set(
    paths
      .filter(
        (parts) =>
          parts.length === 5 &&
          parts[1] === "api" &&
          parts[2] === "organizations" &&
          parts[4] === "usage",
      )
      .map((parts) => parts[3]),
  );
  const ids = new Set(
    nodes(
      document,
      'header[data-account-id],nav[data-account-id],header [data-account-id],nav [data-account-id],[data-testid*="profile"][data-account-id]',
    ).map((el) => el.getAttribute("data-account-id")),
  );
  for (const parts of paths) {
    if (
      ["api", "backend-api"].includes(parts[1]) &&
      parts[2] === "accounts" &&
      parts[3] === account
    )
      ids.add(parts[3]);
  }
  if (ids.size && (!ids.has(account) || ids.size !== 1))
    return state("mismatch");
  const accountMatch = ids.has(account);
  if (organization && orgs.size && (!orgs.has(organization) || orgs.size !== 1))
    return state("mismatch");
  if (
    email &&
    addresses.size &&
    (!addresses.has(email.toLowerCase()) || addresses.size !== 1)
  )
    return state("mismatch");
  if (organization && orgs.size !== 1) return state("organization");
  if (
    !accountMatch &&
    !(organization && email && addresses.has(email.toLowerCase()))
  )
    return state("account");
  const read = step === "read";
  const dialogs = nodes(
    document,
    '[role="dialog"],dialog[open],[role="alertdialog"]',
  );
  const confirm = step === "confirm";
  if (confirm && !dialogs.length) return state("waiting");
  if (dialogs.length !== (confirm ? 1 : 0)) return state("ambiguous");
  const root = confirm
    ? dialogs[0]
    : document.querySelector("main") || document.body;
  const clean = (s) =>
    s
      .normalize("NFD")
      .replace(/[\u0300-\u036f]/g, "")
      .trim()
      .toLowerCase()
      .replace(/\s+/g, " ");
  const buttons = nodes(root, 'button,[role="button"]').filter(
    (button) =>
      /^(reset for free|redefinir gratuitamente|redefinir gratis|reiniciar gratuitamente|restablecer gratis|restablecer gratuitamente|usar reset gratuito|use free reset)$/.test(
        clean(button.innerText || button.getAttribute("aria-label") || ""),
      ) &&
      !button.disabled &&
      button.getAttribute("aria-disabled") !== "true",
  );
  if (!buttons.length && read) {
    if (
      /no (available |remaining )?(limit )?resets|\b0 (available )?resets|nenhum reset disponivel|no hay restablecimientos/.test(
        clean(root.innerText),
      )
    )
      return state("empty");
    return state("verified");
  }
  if (buttons.length !== 1) return state("ambiguous");
  const button = buttons[0];
  const card = confirm
    ? root
    : button.closest('article,section,[role="group"],[data-testid*="reset"]') ||
      button.parentElement?.parentElement;
  if (!card) return state("ambiguous");
  const text = clean(card.innerText);
  if (
    /[$€£¥]|purchase|pay now|pagar|comprar|buy now|billing|upgrade|checkout|assinatura|pagamento|payment|credit card|cartao|tarjeta/.test(
      text,
    )
  )
    return state("payment");
  const times = Array.from(card.querySelectorAll("time[datetime]"))
    .map((t) => Date.parse(t.dateTime))
    .filter(Number.isFinite);
  const entry = {
    Status: "offer",
    FiveHour: /5[- ]?(hours?|horas?|h\b)|five[- ]hour|cinco horas/.test(text),
    Weekly: /weekly|week limit|7[- ]day|semanal|semana/.test(text),
    Fable: /\bfable\b/.test(text),
    Expires:
      times.length === 1 && /expir|vence|caduc/.test(text)
        ? Math.floor(times[0] / 1000)
        : 0,
  };
  if (entry.Fable) entry.Weekly = false;
  if (entry.Expires && entry.Expires * 1000 <= Date.now())
    return state("ambiguous");
  if (!entry.FiveHour && !entry.Weekly && !entry.Fable)
    return state("ambiguous");
  if (read) return entry;
  if (
    !prior ||
    prior.Status !== "offer" ||
    prior.FiveHour !== entry.FiveHour ||
    prior.Weekly !== entry.Weekly ||
    prior.Fable !== entry.Fable ||
    ((!confirm || entry.Expires) && prior.Expires !== entry.Expires) ||
    (entry.Expires && entry.Expires * 1000 <= Date.now())
  )
    return state("ambiguous");
  button.click();
  return state(confirm ? "sent" : "opened");
}
