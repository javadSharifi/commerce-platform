import test from 'node:test';
import assert from 'node:assert';
import { readFileSync } from 'node:fs';
import React from 'react';
import { renderToString } from 'react-dom/server';
import {
  Button,
  Input,
  Textarea,
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
  CardFooter,
  Badge,
  Alert,
  EmptyState,
  isValidHexColor,
  isValidRadius,
  isValidScale,
  DEFAULT_PRIMARY_COLOR,
  DEFAULT_RADIUS,
  DEFAULT_SCALE,
  PRESET_PRIMARY_COLORS,
  RADIUS_OPTIONS,
  SCALE_OPTIONS,
  TEMPLATE_CATALOG,
  DEFAULT_TEMPLATE_ID,
  TEMPLATE_VERSION_POLICY,
  isValidTemplateId,
  isValidTemplateVersion,
  getTemplateMeta,
  resolveTemplateMeta,
  resolveTemplateMetaWithVersion,
  PALETTE_CATALOG,
  DEFAULT_PALETTE_ID,
  isValidPaletteId,
  getPaletteMeta,
  resolvePaletteMeta,
} from '../dist/index.js';

test('Template Catalog - Metadata & Safe Fallback', () => {
  assert.strictEqual(DEFAULT_TEMPLATE_ID, 'family-clinic');
  assert.strictEqual(TEMPLATE_CATALOG.length >= 2, true);

  const familyClinic = TEMPLATE_CATALOG.find((t) => t.id === 'family-clinic');
  assert.ok(familyClinic);
  assert.strictEqual(familyClinic.version, '1.0.0');
  assert.strictEqual(familyClinic.daisyTheme, 'family-clinic');
  assert.ok(familyClinic.descriptionFa.length > 0);

  const minimal = TEMPLATE_CATALOG.find((t) => t.id === 'minimal');
  assert.ok(minimal);
  assert.strictEqual(minimal.version, '1.0.0');
  assert.strictEqual(minimal.labelFa, 'مینیمال');
  assert.strictEqual(minimal.daisyTheme, 'minimal');
  assert.ok(minimal.descriptionFa.length > 0);

  const clinical = TEMPLATE_CATALOG.find((t) => t.id === 'clinical');
  assert.ok(clinical);
  assert.strictEqual(clinical.version, '1.0.0');
  assert.strictEqual(clinical.labelFa, 'کلینیکال');
  assert.strictEqual(clinical.daisyTheme, 'clinical');
  assert.ok(clinical.descriptionFa.length > 0);

  const mobileApp = TEMPLATE_CATALOG.find((t) => t.id === 'mobile-app');
  assert.ok(mobileApp);
  assert.strictEqual(mobileApp.version, '1.0.0');
  assert.strictEqual(mobileApp.labelFa, 'اپلیکیشن موبایل');
  assert.strictEqual(mobileApp.daisyTheme, 'mobile-app');
  assert.ok(mobileApp.descriptionFa.length > 0);

  const editorial = TEMPLATE_CATALOG.find((t) => t.id === 'editorial');
  assert.ok(editorial);
  assert.strictEqual(editorial.version, '1.0.0');
  assert.strictEqual(editorial.labelFa, 'ادیتوریال');
  assert.strictEqual(editorial.daisyTheme, 'editorial');
  assert.ok(editorial.descriptionFa.length > 0);

  // Validation
  assert.strictEqual(isValidTemplateId('family-clinic'), true);
  assert.strictEqual(isValidTemplateId('minimal'), true);
  assert.strictEqual(isValidTemplateId('clinical'), true);
  assert.strictEqual(isValidTemplateId('mobile-app'), true);
  assert.strictEqual(isValidTemplateId('editorial'), true);
  assert.strictEqual(isValidTemplateId('non-existent'), false);
  assert.strictEqual(isValidTemplateId(''), false);

  // Getter
  assert.strictEqual(getTemplateMeta('family-clinic')?.id, 'family-clinic');
  assert.strictEqual(getTemplateMeta('minimal')?.id, 'minimal');
  assert.strictEqual(getTemplateMeta('clinical')?.id, 'clinical');
  assert.strictEqual(getTemplateMeta('mobile-app')?.id, 'mobile-app');
  assert.strictEqual(getTemplateMeta('editorial')?.id, 'editorial');
  assert.strictEqual(getTemplateMeta('unknown'), undefined);

  // Safe Fallback
  assert.strictEqual(resolveTemplateMeta('clinical').id, 'clinical');
  assert.strictEqual(resolveTemplateMeta('mobile-app').id, 'mobile-app');
  assert.strictEqual(resolveTemplateMeta('unknown-id').id, 'family-clinic');
  assert.strictEqual(resolveTemplateMeta(null).id, 'family-clinic');
  assert.strictEqual(resolveTemplateMeta(undefined).id, 'family-clinic');
});

test('Palette catalog exposes the registered palettes and rejects unknown IDs', () => {
  assert.strictEqual(DEFAULT_PALETTE_ID, 'teal-emerald');

  const expectedIds = ['teal-emerald', 'calm-sage', 'ocean-trust', 'warm-sand', 'royal-plum', 'stitch-editorial'];
  assert.deepStrictEqual(
    PALETTE_CATALOG.map((p) => p.id),
    expectedIds
  );

  for (const p of PALETTE_CATALOG) {
    assert.ok(p.id.length > 0);
    assert.ok(p.labelFa.length > 0);
    assert.ok(p.descriptionFa.length > 0);
    assert.match(p.primaryColor, /^#[0-9a-fA-F]{6}$/);

    // Verify all semantic tokens are defined with valid hex codes
    const { tokens } = p;
    assert.match(tokens.colorBase100, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorBase200, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorBase300, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorBaseContent, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorPrimary, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorPrimaryContent, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorSecondary, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorSecondaryContent, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorAccent, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorAccentContent, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorNeutral, /^#[0-9a-fA-F]{6}$/);
    assert.match(tokens.colorNeutralContent, /^#[0-9a-fA-F]{6}$/);
  }

  // Validation
  for (const id of expectedIds) {
    assert.strictEqual(isValidPaletteId(id), true);
  }
  const stitch = resolvePaletteMeta('stitch-editorial');
  assert.equal(stitch.primaryColor, '#2d4f43');
  assert.equal(stitch.tokens.colorBase100, '#faf9f6');
  assert.equal(stitch.tokens.colorBase200, '#f3efe9');
  assert.equal(stitch.tokens.colorSurfaceCard, '#ffffff');
  assert.equal(stitch.tokens.colorAccent, '#c9825b');
  assert.strictEqual(isValidPaletteId('invalid_palette'), false);
  assert.strictEqual(isValidPaletteId(''), false);
  assert.strictEqual(isValidPaletteId(null), false);
  assert.strictEqual(isValidPaletteId(undefined), false);

  // Prototype attack resistance (PSY-5.17 / PSY-6.1)
  for (const protoKey of ['toString', 'valueOf', 'constructor', '__proto__', 'hasOwnProperty']) {
    assert.strictEqual(isValidPaletteId(protoKey), false);
    assert.strictEqual(resolvePaletteMeta(protoKey).id, 'teal-emerald');
  }

  // Safe fallback
  assert.strictEqual(resolvePaletteMeta(undefined).id, 'teal-emerald');
  assert.strictEqual(resolvePaletteMeta(null).id, 'teal-emerald');
  assert.strictEqual(resolvePaletteMeta('').id, 'teal-emerald');
  assert.strictEqual(resolvePaletteMeta('unknown').id, 'teal-emerald');
  assert.strictEqual(resolvePaletteMeta('ocean-trust').id, 'ocean-trust');
  assert.strictEqual(resolvePaletteMeta('warm-sand').id, 'warm-sand');
  assert.strictEqual(resolvePaletteMeta('royal-plum').id, 'royal-plum');
});

test('Tokens & Presets validation', () => {
  assert.strictEqual(isValidHexColor('#0284c7'), true);
  assert.strictEqual(isValidHexColor('#ffffff'), true);
  assert.strictEqual(isValidHexColor('invalid'), false);
  assert.strictEqual(isValidHexColor('#123'), false);

  assert.strictEqual(isValidRadius('sm'), true);
  assert.strictEqual(isValidRadius('md'), true);
  assert.strictEqual(isValidRadius('lg'), true);
  assert.strictEqual(isValidRadius('xl'), false);

  assert.strictEqual(isValidScale('sm'), true);
  assert.strictEqual(isValidScale('md'), true);
  assert.strictEqual(isValidScale('lg'), true);
  assert.strictEqual(isValidScale('2xl'), false);

  assert.strictEqual(DEFAULT_PRIMARY_COLOR, '#0284c7');
  assert.strictEqual(DEFAULT_RADIUS, 'md');
  assert.strictEqual(DEFAULT_SCALE, 'md');

  assert.strictEqual(PRESET_PRIMARY_COLORS.length >= 6, true);
  for (const preset of PRESET_PRIMARY_COLORS) {
    assert.strictEqual(isValidHexColor(preset.value), true);
    assert.ok(preset.labelFa.length > 0);
  }

  assert.strictEqual(RADIUS_OPTIONS.length, 3);
  assert.strictEqual(SCALE_OPTIONS.length, 3);
});

test('Primitives SSR - Button renders properly', () => {
  const html = renderToString(React.createElement(Button, { variant: 'primary', size: 'md' }, 'کلیک کنید'));
  assert.match(html, /<button/);
  assert.match(html, /btn-primary/);
  assert.match(html, /btn-md/);
  assert.match(html, /کلیک کنید/);
});

test('Primitives SSR - Input renders with DaisyUI classes', () => {
  const html = renderToString(
    React.createElement(Input, {
      placeholder: 'شماره تلفن',
      size: 'md',
      isError: true,
      defaultValue: '۰۹۱۲۰۰۰۰۰۰۰',
    })
  );
  assert.match(html, /<input/);
  assert.match(html, /input-bordered/);
  assert.match(html, /input-md/);
  assert.match(html, /input-error/);
  assert.match(html, /۰۹۱۲۰۰۰۰۰۰۰/);
});

test('Primitives SSR - Textarea renders with DaisyUI classes', () => {
  const html = renderToString(
    React.createElement(Textarea, {
      placeholder: 'توضیحات کلینیک',
      size: 'lg',
      isError: false,
      defaultValue: 'مرکز تخصصی روان‌درمانی',
    })
  );
  assert.match(html, /<textarea/);
  assert.match(html, /textarea-bordered/);
  assert.match(html, /textarea-lg/);
  assert.match(html, /مرکز تخصصی روان‌درمانی/);
});

test('Primitives SSR - Card structure renders semantic markup', () => {
  const cardElement = React.createElement(
    Card,
    null,
    React.createElement(
      CardHeader,
      null,
      React.createElement(CardTitle, null, 'عنوان کارت'),
      React.createElement(CardDescription, null, 'توضیحات کوتاه کارت')
    ),
    React.createElement(CardContent, null, 'محتوای اصلی کارت'),
    React.createElement(
      CardFooter,
      null,
      React.createElement(Button, { variant: 'primary' }, 'اقدام')
    )
  );

  const html = renderToString(cardElement);
  assert.match(html, /card bg-base-100/);
  assert.match(html, /card-title/);
  assert.match(html, /card-body/);
  assert.match(html, /card-actions/);
  assert.match(html, /justify-end/);
  assert.match(html, /عنوان کارت/);
  assert.match(html, /محتوای اصلی کارت/);
  assert.match(html, /btn-primary/);
});

test('Primitives SSR - Badge renders with DaisyUI classes', () => {
  const html = renderToString(React.createElement(Badge, { variant: 'success', size: 'sm' }, 'فعال'));
  assert.match(html, /<span/);
  assert.match(html, /badge/);
  assert.match(html, /badge-success/);
  assert.match(html, /badge-sm/);
  assert.match(html, /فعال/);
});

test('Primitives SSR - Alert renders with role and DaisyUI classes', () => {
  const html = renderToString(
    React.createElement(Alert, { variant: 'warning' }, 'نوبت شما در انتظار تأیید است.')
  );
  assert.match(html, /role="alert"/);
  assert.match(html, /alert-warning/);
  assert.match(html, /نوبت شما در انتظار تأیید است\./);
});

test('Primitives SSR - EmptyState renders with title and action', () => {
  const html = renderToString(
    React.createElement(EmptyState, {
      title: 'هنوز نوبتی ثبت نشده است',
      description: 'برای دریافت وقت ویزیت روی دکمه زیر کلیک کنید.',
      action: React.createElement(Button, { variant: 'primary' }, 'رزرو نوبت جدید'),
    })
  );
  assert.match(html, /هنوز نوبتی ثبت نشده است/);
  assert.match(html, /برای دریافت وقت ویزیت روی دکمه زیر کلیک کنید\./);
  assert.match(html, /رزرو نوبت جدید/);
});

function hexLuminance(hex) {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const srgb = parseInt(hex.slice(i, i + 2), 16) / 255;
    return srgb <= 0.03928 ? srgb / 12.92 : ((srgb + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrastRatio(fg, bg) {
  const l1 = hexLuminance(fg);
  const l2 = hexLuminance(bg);
  return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
}

test('P6-T06: Every palette enforces WCAG AA (>= 4.5:1) foreground/background contrast and matches palettes.css', () => {
  const palettesCss = readFileSync(new URL('../src/styles/palettes.css', import.meta.url), 'utf8');

  for (const p of PALETTE_CATALOG) {
    const t = p.tokens;
    const cardSurface = t.colorSurfaceCard || t.colorBase100;
    const pairs = [
      ['baseContent on base100', t.colorBaseContent, t.colorBase100],
      ['baseContent on base200', t.colorBaseContent, t.colorBase200],
      ['baseContent on cardSurface', t.colorBaseContent, cardSurface],
      ['primary on base100', t.colorPrimary, t.colorBase100],
      ['primary on cardSurface', t.colorPrimary, cardSurface],
      ['primaryContent on primary', t.colorPrimaryContent, t.colorPrimary],
      ['secondaryContent on secondary', t.colorSecondaryContent, t.colorSecondary],
      ['accentContent on accent', t.colorAccentContent, t.colorAccent],
      ['neutralContent on neutral', t.colorNeutralContent, t.colorNeutral],
    ];

    for (const [label, fg, bg] of pairs) {
      const ratio = contrastRatio(fg, bg);
      assert.ok(
        ratio >= 4.5,
        `Palette "${p.id}" pair "${label}" (${fg} on ${bg}) must reach WCAG AA 4.5:1, got ${ratio.toFixed(2)}:1`
      );
    }

    const blockMatch = palettesCss.match(
      new RegExp(`html\\[data-palette="${p.id}"\\]\\s*\\{([\\s\\S]*?)\\}`)
    );
    assert.ok(blockMatch, `palettes.css must define html[data-palette="${p.id}"]`);
    const block = blockMatch[1];
    const cssPairs = [
      ['--color-base-100', t.colorBase100],
      ['--color-base-200', t.colorBase200],
      ['--color-base-300', t.colorBase300],
      ['--color-base-content', t.colorBaseContent],
      ['--color-primary', t.colorPrimary],
      ['--color-primary-content', t.colorPrimaryContent],
      ['--color-secondary', t.colorSecondary],
      ['--color-secondary-content', t.colorSecondaryContent],
      ['--color-accent', t.colorAccent],
      ['--color-accent-content', t.colorAccentContent],
      ['--color-neutral', t.colorNeutral],
      ['--color-neutral-content', t.colorNeutralContent],
    ];
    for (const [prop, expectedHex] of cssPairs) {
      assert.match(
        block,
        new RegExp(`${prop}:\\s*${expectedHex};`, 'i'),
        `palettes.css for ${p.id} must match ${prop}: ${expectedHex}`
      );
    }
  }
});

test('P6-T07: Theme manifest matches UI catalogs, CSS selectors, defaults, and version resolution behavior', () => {
  const manifest = JSON.parse(
    readFileSync(new URL('../../contracts/psychology/theme-manifest.json', import.meta.url), 'utf8')
  );
  const baseCss = readFileSync(new URL('../src/styles/base.css', import.meta.url), 'utf8');
  const palettesCss = readFileSync(new URL('../src/styles/palettes.css', import.meta.url), 'utf8');

  assert.strictEqual(manifest.version_policy.mode, 'audit_marker');
  assert.strictEqual(manifest.version_policy.render_resolution, 'active_by_template_id');
  assert.strictEqual(manifest.version_policy.breaking_change_strategy, 'new_template_id');
  assert.strictEqual(TEMPLATE_VERSION_POLICY.mode, 'audit-marker');
  assert.strictEqual(TEMPLATE_VERSION_POLICY.renderBy, 'template_id');

  assert.strictEqual(DEFAULT_TEMPLATE_ID, manifest.defaults.template_id);
  assert.strictEqual(DEFAULT_PALETTE_ID, manifest.defaults.palette_id);
  assert.strictEqual(DEFAULT_RADIUS, manifest.defaults.theme_radius);
  assert.strictEqual(DEFAULT_SCALE, manifest.defaults.theme_scale);

  assert.deepStrictEqual(
    TEMPLATE_CATALOG.map((t) => ({ id: t.id, version: t.version, daisy_theme: t.daisyTheme })),
    manifest.templates
  );
  assert.deepStrictEqual(
    PALETTE_CATALOG.map((p) => ({ id: p.id, primary_color: p.primaryColor })),
    manifest.palettes
  );
  assert.deepStrictEqual(RADIUS_OPTIONS.map((r) => r.value), manifest.radii);
  assert.deepStrictEqual(SCALE_OPTIONS.map((s) => s.value), manifest.scales);

  for (const r of manifest.radii) {
    assert.match(baseCss, new RegExp(`\\[data-radius="${r}"\\]`));
  }
  for (const s of manifest.scales) {
    assert.match(baseCss, new RegExp(`\\[data-scale="${s}"\\]`));
  }
  for (const p of manifest.palettes) {
    assert.match(palettesCss, new RegExp(`html\\[data-palette="${p.id}"\\]`));
  }

  // Version validation & resolution semantics
  assert.strictEqual(isValidTemplateVersion('1.0.0'), true);
  assert.strictEqual(isValidTemplateVersion('2.10.3'), true);
  assert.strictEqual(isValidTemplateVersion('1.0'), false);
  assert.strictEqual(isValidTemplateVersion('v1.0.0'), false);

  const exact = resolveTemplateMetaWithVersion('editorial', '1.0.0');
  assert.strictEqual(exact.resolvedId, 'editorial');
  assert.strictEqual(exact.activeVersion, '1.0.0');
  assert.strictEqual(exact.persistedVersion, '1.0.0');
  assert.strictEqual(exact.versionStatus, 'current');

  const omitted = resolveTemplateMetaWithVersion('clinical', null);
  assert.strictEqual(omitted.resolvedId, 'clinical');
  assert.strictEqual(omitted.activeVersion, '1.0.0');
  assert.strictEqual(omitted.persistedVersion, null);
  assert.strictEqual(omitted.versionStatus, 'current');

  const legacy = resolveTemplateMetaWithVersion('editorial', '0.9.0');
  assert.strictEqual(legacy.resolvedId, 'editorial');
  assert.strictEqual(legacy.activeVersion, '1.0.0');
  assert.strictEqual(legacy.persistedVersion, '0.9.0');
  assert.strictEqual(legacy.versionStatus, 'upgraded');

  const unknownVer = resolveTemplateMetaWithVersion('mobile-app', '9.9.9');
  assert.strictEqual(unknownVer.resolvedId, 'mobile-app');
  assert.strictEqual(unknownVer.activeVersion, '1.0.0');
  assert.strictEqual(unknownVer.versionStatus, 'upgraded');

  const unknownId = resolveTemplateMetaWithVersion('legacy-v0', '0.5.0');
  assert.strictEqual(unknownId.resolvedId, 'family-clinic');
  assert.strictEqual(unknownId.activeVersion, '1.0.0');
  assert.strictEqual(unknownId.persistedVersion, '0.5.0');
  assert.strictEqual(unknownId.versionStatus, 'fallback');

  const protoId = resolveTemplateMetaWithVersion('toString', '1.0.0');
  assert.strictEqual(protoId.resolvedId, 'family-clinic');
  assert.strictEqual(protoId.versionStatus, 'fallback');
});
