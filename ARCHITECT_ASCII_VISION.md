# Architect TUI - ASCII Vision

## 1. Main Dashboard: Pattern Observatory

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ ARCHITECT  🔍 Observing  │  Repo: prem-app  │  Branch: feature/auth        │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─ Detected Architecture ─────────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  UI Layer (12 components)                    Confidence: 87%         │   │
│  │  ├── LoginForm.tsx              ████████████  98%  (JSX detected)   │   │
│  │  ├── UserCard.tsx               ███████████░  95%  (React hooks)    │   │
│  │  ├── auth/AuthGuard.tsx         ████████░░░░  78%  ?                │   │
│  │  │   └─ Low confidence: Mixes UI + business logic                   │   │
│  │  └── hooks/useAuth.ts           ░░░░████████  82%  (custom hook)    │   │
│  │       └─ Ambiguous: Could be State or Domain layer                  │   │
│  │                                                                      │   │
│  │  State Layer (4 components)                 Confidence: 91%         │   │
│  │  ├── auth-store.ts              ████████████  99%  (Zustand store)  │   │
│  │  └── user-context.tsx           ██████████░░  88%  (React Context)  │   │
│  │                                                                      │   │
│  │  Domain Layer (6 components)                Confidence: 72%         │   │
│  │  ├── auth/AuthService.ts        █████████░░░  85%  (no React deps)  │   │
│  │  └── utils/auth-helpers.ts      ░░░░░░░░░░░░  35%  ???              │   │
│  │       └─ Unclassified: Mixed concerns detected                      │   │
│  │                                                                      │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ Emerging Patterns (last 30 days) ──────────────────────────────────┐   │
│  │                                                                       │   │
│  │  📈 New pattern: "Domain-driven hooks"                               │   │
│  │     4 new hooks in domain/ folder (previously all in hooks/)         │   │
│  │     Started by: @sarah (3 PRs), adopted by 2 others                  │   │
│  │     [View examples]  [Mark as convention]                            │   │
│  │                                                                      │   │
│  │  ⚠️  Drift detected: Coupling increasing                             │   │
│  │     auth-service imports grew: 3 → 7 (last 2 weeks)                  │   │
│  │     [View details]  [Dismiss]                                        │   │
│  │                                                                      │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  [q]uit  [r]efresh  [d]etails  [g]uidance  [t]rends  [s]uggest layer      │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 2. Guidance Mode: "What Should I Do?"

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ GUIDANCE: Adding authentication feature                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  You typed:                                                                 │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │ import { UserAPI } from '../data/user-api';                        │   │
│  │ // ❌ Pattern mismatch detected                                     │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ Team Pattern Analysis ─────────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  Similar UI components (5 found) import from:                        │   │
│  │                                                                       │   │
│  │  ┌───────────────────────────────────────────────────────────────┐   │   │
│  │  │ ✅ auth-domain (3 uses)                                       │   │   │
│  │  │    └─ Used by: LoginForm, AuthModal, UserMenu                 │   │   │
│  │  │    Example:                                                   │   │   │
│  │  │      import { login } from '@/domains/auth';                  │   │   │
│  │  │      // Returns: { user, token }                              │   │   │
│  │  │                                                               │   │   │
│  │  │ ⚠️  user-domain (2 uses) - consider consolidating            │   │   │
│  │  │    └─ Used by: ProfilePage (older pattern)                    │   │   │
│  │  └───────────────────────────────────────────────────────────────┘   │   │
│  │                                                                       │   │
│  │  Why not import from data layer directly?                            │   │
│  │  ┌───────────────────────────────────────────────────────────────┐   │   │
│  │  │ • Couples UI to API structure (breaks when API changes)      │   │   │
│  │  │ • Team convention: UI → Domain → Data (established 6mo ago)  │   │   │
│  │  │ • Domain layer handles auth state + error formatting         │   │   │
│  │  └───────────────────────────────────────────────────────────────┘   │   │
│  │                                                                       │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  [f]ix import  [v]iew examples  [i]gnore pattern  [?]why this rule        │
│                                                                             │
│  Or type your own import: import {  } from '../                          │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 3. Similar Component Finder

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ SIMILAR COMPONENTS: "Building login form"                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  Found 3 similar components implemented recently:                          │
│                                                                             │
│  ┌─ LoginForm.tsx ─────────────────────────────────────────────────────┐   │
│  │ ✅ Most similar (89% pattern match)                                  │   │
│  │                                                                       │   │
│  │  Layer: UI      │  Auth: OAuth + Email                               │   │
│  │  Lines: 145     │  State: Zustand (auth-store)                       │   │
│  │  Author: @sarah │  Domain: auth-domain (login, resetPassword)        │   │
│  │  Age: 2 weeks   │  Tests: 4 unit, 1 e2e                              │   │
│  │                                                                       │   │
│  │  [View code]  [View PR #234]  [Copy structure]                        │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ MagicLinkForm.tsx ─────────────────────────────────────────────────┐   │
│  │ ⚠️  Moderate similarity (67% pattern match)                          │   │
│  │                                                                       │   │
│  │  Layer: UI      │  Auth: Magic link only                             │   │
│  │  Lines: 89      │  State: React Context (older pattern)              │   │
│  │  Author: @alex  │  Note: Uses deprecated auth-context                │   │
│  │                                                                       │   │
│  │  [View code]  [Don't copy - outdated pattern]                         │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  Pattern insights:                                                          │
│  ┌──────────────────────────────────────────────────────────────────────┐   │
│  │ • All forms use react-hook-form + zod for validation                │   │
│  │ • Error handling: Domain layer returns { error, message }           │   │
│  │ • Loading states: Use isLoading from domain hook                    │   │
│  │ • Recent trend: Moving from Context to Zustand (past month)         │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 4. Drift Detection Dashboard

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ ARCHITECTURE HEALTH  │  Report: Last 30 days  │  Generated: 2024-02-05    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─ Overall Health ─────────────────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  Architecture Score: 78/100  (▼ -5 from last month)                  │   │
│  │                                                                       │   │
│  │  ██░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░░   │   │
│  │                                                                       │   │
│  │  Coupling:        42 deps/component (▼ +8%) ⚠️                       │   │
│  │  Layer violations: 3 new (▼ 2 this week)                             │   │
│  │  Dead code:       2 components (no imports for 60+ days)             │   │
│  │  Test coverage:   64% (▲ +3%)                                        │   │
│  │                                                                       │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ Active Drift Alerts ────────────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  🔴 HIGH: auth-service coupling spike                                 │   │
│  │     Dependencies increased: 5 → 12 (past 2 weeks)                    │   │
│  │     New imports: user-service, order-service, payment-service        │   │
│  │     Risk: auth-service becoming "god service"                        │   │
│  │     Authors: @mike (4 PRs), @lisa (2 PRs)                            │   │
│  │                                                                       │   │
│  │     [View dependency graph]  [Suggest refactor]  [Mark acceptable]   │   │
│  │                                                                       │   │
│  │  🟡 MEDIUM: New layer violations in UI                                │   │
│  │     3 UI components now import directly from data layer              │   │
│  │     Pattern: Started with @jordan's feature-auth PR                  │   │
│  │     Suggestion: Extract auth-domain layer                            │   │
│  │                                                                       │   │
│  │     [View affected files]  [Create refactoring task]                 │   │
│  │                                                                       │   │
│  │  🟢 LOW: Dead code detected                                           │   │
│  │     OldAnalytics.ts: No imports for 73 days                        │   │
│  │     MigrationGuide.md: Referenced but not read                     │   │
│  │                                                                       │   │
│  │     [Confirm delete]  [Mark as library code]                         │   │
│  │                                                                       │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ Team Patterns ──────────────────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  📈 Emerging: Domain-driven hooks (4 new this month)                 │   │
│  │     Started by: @sarah → Adopted by: @alex, @jordan, @mike          │   │
│  │     Status: Trending toward team convention                          │   │
│  │                                                                       │   │
│  │  📉 Declining: React Context for auth state                          │   │
│  │     Replaced by: Zustand (auth-store)                                │   │
│  │     Migration: 60% complete                                          │   │
│  │                                                                       │   │
│  │  🆕 New anti-pattern: Services importing sibling internals           │   │
│  │     order-service importing user-service/models (not API)           │   │
│  │     Occurrences: 3 (started last week)                               │   │
│  │                                                                       │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  [1-3] alert details  [t]rends  [e]xport report  [s]ettings               │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 5. Impact Analysis (Before Refactor)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ IMPACT ANALYSIS: Refactoring auth-service                                  │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  Proposed change: Split auth-service into auth-domain + auth-api           │
│  Confidence: Based on static analysis + git history                        │
│                                                                             │
│  ┌─ Blast Radius ───────────────────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  Directly Affected (12 files)                                        │   │
│  │  ● auth-service/index.ts              ● auth-middleware.ts           │   │
│  │  ● login.tsx                          ● AuthGuard.tsx                │   │
│  │  ... and 8 more [view all]                                           │   │
│  │                                                                       │   │
│  │  Transitive Dependencies (28 files)                                  │   │
│  │  ○ user-service (via auth-middleware)                                │   │
│  │  ○ order-service (via User type)                                     │   │
│  │  ○ 26 more [view graph]                                              │   │
│  │                                                                       │   │
│  │  Test Files to Update (8 files)                                      │   │
│  │  ○ auth.test.ts                       ○ e2e/login.spec.ts            │   │
│  │                                                                       │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ Historical Coupling ────────────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  These files change together with auth-service (80%+ co-change):    │   │
│  │                                                                       │   │
│  │  login.tsx                    ████████████████████  94%              │   │
│  │  auth-middleware.ts           █████████████████░░░  87%              │   │
│  │  user-service.ts              ████████████████░░░░  82%              │   │
│  │  session-store.ts             ██████████████░░░░░░  76%              │   │
│  │                                                                       │   │
│  │  Risk: High coupling means refactor will require coordinated changes │   │
│  │                                                                       │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ Estimated Effort ───────────────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  Based on similar refactors in this codebase:                        │   │
│  │                                                                       │   │
│  │  • 12 files to modify directly                                       │   │
│  │  • 8 test files to update                                            │   │
│  │  • 28 files potentially affected (verify manually)                   │   │
│  │  • Similar refactor took: 3 days (payment-service split)             │   │
│  │                                                                       │   │
│  │  Suggested approach:                                                 │   │
│  │  1. Extract auth-domain first (keep auth-service as facade)          │   │
│  │  2. Migrate consumers 3-4 at a time                                  │   │
│  │  3. Remove auth-service facade after all migrated                    │   │
│  │                                                                       │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  [g]enerate refactor plan  [v]iew dependency graph  [s]chedule task       │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 6. VS Code Extension: Inline Suggestions

```typescript
// FILE: src/components/LoginForm.tsx
// CURSOR: After typing import { 

import { useState } from 'react';
import { 
          ┌─────────────────────────────────────────────────────────┐
          │  Architect Suggestions (based on team patterns)        │
          ├─────────────────────────────────────────────────────────┤
          │                                                         │
          │  ✅ Recommended for UI components (used 5x):           │
          │     • useAuth    from '@/domains/auth'                 │
          │     • LoginData  from '@/domains/auth/types'           │
          │                                                         │
          │  ⚠️  Avoid (creates coupling):                         │
          │     • UserAPI    from '@/data/user-api'  [why?]        │
          │     • authStore  from '@/state/auth-store' [use hook]  │
          │                                                         │
          │  💡 New pattern emerging:                              │
          │     • useAuthFlow from '@/domains/auth/hooks' (2 uses) │
          │                                                         │
          └─────────────────────────────────────────────────────────┘

// After selecting useAuth:
import { useAuth } from '@/domains/auth';
                              ┌──────────────────────────────────────┐
                              │ useAuth hook                         │
                              ├──────────────────────────────────────┤
                              │ Returns: { user, login, logout }    │
                              │ Used by: LoginForm, UserMenu, etc   │
                              │ Layer: Domain (abtracts data layer) │
                              │ Confidence: 98% (well-established)  │
                              └──────────────────────────────────────┘

function LoginForm() {
  const { login } = useAuth();
  // ...
}
```

---

## 7. Observation Mode (Runtime Confidence Boost)

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ OBSERVATION MODE  │  Session: "Testing auth flow"  │  Duration: 12:34      │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  Status: ● Recording component interactions...                             │
│                                                                             │
│  ┌─ Observed Execution Paths ───────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  LoginFlow (observed 3 times)                                        │   │
│  │  ┌───────────┐    ┌───────────┐    ┌───────────┐    ┌───────────┐   │   │
│  │  │LoginForm  │───►│useAuth    │───►│auth-domain│───►│auth-api   │   │   │
│  │  │  (UI)     │    │ (state)   │    │ (domain)  │    │ (data)    │   │   │
│  │  └───────────┘    └───────────┘    └───────────┘    └───────────┘   │   │
│  │                                                           │          │   │
│  │                                                           ▼          │   │
│  │                                                    ┌───────────┐     │   │
│  │                                                    │DynamoDB   │     │   │
│  │                                                    └───────────┘     │   │
│  │                                                                       │   │
│  │  Confidence boosted:                                                   │   │
│  │  • LoginForm.tsx    78% → 95% ✓ (confirmed UI layer usage)            │   │
│  │  • auth-domain.ts   85% → 98% ✓ (confirmed domain abstraction)        │   │
│  │                                                                       │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─ Dead Code Candidates ────────────────────────────────────────────────┐   │
│  │                                                                       │   │
│  │  These components were imported but never rendered:                   │   │
│  │  ⚠️  LegacyLoginForm.tsx (imported in App.tsx but not in JSX)        │   │
│  │     Last observed: 45 days ago                                        │   │
│  │     Suggestion: Remove import or verify feature flag                  │   │
│  │                                                                       │   │
│  └──────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  Press [Ctrl+C] to stop and save observations                              │
│                                                                             │
│  Observed: 47 component renders, 12 API calls, 8 state updates             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 8. Architecture Evolution Timeline

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ ARCHITECTURE EVOLUTION  │  Timeline: Jan 2024 → Feb 2024                   │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  Jan 15                    Feb 1                    Feb 5 (now)           │
│    │                         │                         │                   │
│    ▼                         ▼                         ▼                   │
│                                                                             │
│  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐              │
│  │   Monolith  │       │   Split 1   │       │   Current   │              │
│  │             │       │             │       │             │              │
│  │  auth-svc   │       │  auth-api   │◄─────►│  auth-api   │              │
│  │     │       │       │     │       │       │     │       │              │
│  │     ▼       │       │     ▼       │       │     ▼       │              │
│  │  user-db    │       │  auth-domain│       │  auth-domain│              │
│  │             │       │     │       │       │     │       │              │
│  │  order-svc  │       │     ▼       │       │     ▼       │              │
│  │     │       │       │  user-db    │       │  auth-db    │◄── NEW       │
│  │     ▼       │       │             │       │             │              │
│  │  user-db    │       │  order-svc  │       │  order-svc  │              │
│  │             │       │  (unchanged)│       │     │       │              │
│  └─────────────┘       └─────────────┘       │     ▼       │              │
│                                              │  order-db   │◄── NEW       │
│                                              │             │              │
│                                              └─────────────┘              │
│                                                                             │
│  Changes:                                                                  │
│  • Jan 20: auth-service split into api + domain layers (by @sarah)        │
│  • Jan 28: auth-db extracted from shared user-db (by @mike)               │
│  • Feb 3: order-db created, reducing coupling (by @lisa)                  │
│                                                                             │
│  Metrics evolution:                                                        │
│  • Coupling score:    52 → 38 → 31 (▼ 40% improvement)                    │
│  • Layer violations:  12 → 5 → 3 (▼ 75% improvement)                      │
│  • Test coverage:     54% → 61% → 64% (▲ 18% improvement)                 │
│                                                                             │
│  [←/→] Navigate time  [enter] view commit  [d]rift analysis              │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## Summary: Key UI Patterns

1. **Confidence visualization**: Bars (████████░░) show certainty of layer detection
2. **Pattern highlighting**: "Used by X other components" builds trust through social proof
3. **Drift alerts**: Clear severity (🔴🟡🟢) + actionable context ("started by @user")
4. **Guidance not gates**: Suggestions with examples, not blocks with errors
5. **Evolution tracking**: Timeline view shows architecture health over time
