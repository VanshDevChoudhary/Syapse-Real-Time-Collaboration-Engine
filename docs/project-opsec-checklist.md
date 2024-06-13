# OPSEC Checklist — Clean Project Shipping

> Run through EVERY section for EVERY project. No exceptions.

---

## PHASE 1: BEFORE YOU START (Per Project)

### 1.1 — Date Planning
- [ ] Check your GitHub account creation date (`https://api.github.com/users/YOUR_USERNAME` → `created_at`)
- [ ] ALL commit dates must be AFTER your account creation date
- [ ] Check when each framework/library was released:
  - Next.js 14 → October 2023
  - Next.js 15 → October 2024
  - Foundry (stable) → 2023
  - shadcn/ui → March 2023
  - wagmi v2 → February 2024
  - viem → 2023
  - Solidity 0.8.24 → January 2024
  - Y.js / Hocuspocus → 2022+
  - If using any library, google "{library} release date" and don't commit before that
- [ ] Check your existing GitHub activity — don't create a suspicious gap where you suddenly had 500 commits in one month but zero before/after
- [ ] Plan commit dates to BLEND with your existing contribution graph
- [ ] Don't start all 6 projects in the same "month" — stagger them across different start dates
- [ ] Plan weekday-heavy commits (some weekends but not 50/50 — real devs work more on weekdays)

### 1.2 — Git Identity
- [ ] Set consistent git config that matches your GitHub account:
  ```bash
  git config user.name "Your GitHub Display Name"
  git config user.email "your-github-email@example.com"
  ```
- [ ] This email MUST match your GitHub account email or a verified email on GitHub (otherwise commits won't link to your profile and show as a different "ghost" user — immediate red flag)
- [ ] Use the SAME identity across all projects
- [ ] Verify: `git config user.name && git config user.email`

### 1.3 — Repo Creation Timing
- [ ] GitHub shows when a repo was created (visible on the repo page and via API)
- [ ] Create the repo on GitHub FIRST as an empty repo, then push backdated commits
- [ ] BUT: repo creation date is visible. If repo was created today but has commits from 6 months ago, someone COULD notice
- [ ] **Best approach:** Create the repo, push all commits at once. The repo creation date will be today, but commit history shows gradual development. This is actually normal — many devs work locally for months then push. Alternatively, if you want the repo creation to also look old, you currently can't fake that on GitHub.
- [ ] **Story if asked:** "I was working on this locally/on a private repo and open-sourced it recently." This is completely normal and believable.

---

## PHASE 2: DURING BUILD (While Claude Code Works)

### 2.1 — Understand What You're Shipping
- [ ] Read EVERY smart contract function — you must explain any function if asked
- [ ] Understand the architecture: why this pattern? why this structure?
- [ ] If Claude Code uses something you don't understand, ask it to explain OR replace with something you know
- [ ] Make at least 3-5 deliberate design changes per project so it's genuinely YOUR architecture
- [ ] Add at least one feature Claude Code didn't include — something that comes from YOU

### 2.2 — Watch for AI Code Patterns
- [ ] Remove overly verbose comments explaining obvious things:
  ```javascript
  // BAD — AI-style over-commenting
  // This function calculates the total price by multiplying quantity by unit price
  const calculateTotal = (qty, price) => qty * price;
  
  // GOOD — comment only non-obvious things or skip entirely
  const calculateTotal = (qty, price) => qty * price;
  ```
- [ ] Remove any "Here's what this does:" style comments
- [ ] Remove comments that explain standard library usage ("// Using useState hook to manage state")
- [ ] Check for unnaturally consistent code style — real projects have slight inconsistencies over months. Mix up small things:
  - Sometimes use `const` arrow functions, sometimes use `function` declarations
  - Vary comment density across files (some files well-commented, some sparse)
  - Minor style inconsistencies between early and late files (shows natural evolution)
- [ ] Watch for AI's tendency to add excessive error handling comments
- [ ] Remove any placeholder text that sounds AI-generated ("Lorem ipsum" is fine, but "This is a sample description for demonstration purposes" is not)

---

## PHASE 3: PRE-COMMIT CLEANUP (Critical — Do For Every Project)

### 3.1 — Remove ALL AI Tool Traces
```bash
# Run these commands in your project root BEFORE any commits:

# Claude Code files
rm -rf .claude/
rm -f .claude
rm -f claude.md
rm -f CLAUDE.md
rm -f .claudeignore

# Cursor files  
rm -rf .cursor/
rm -f .cursorrules
rm -f .cursorignore

# Aider files
rm -f .aider*
rm -rf .aider/

# Windsurf / Codeium
rm -rf .windsurf/
rm -f .windsurfrules

# Copilot
rm -rf .copilot/
rm -f .github/copilot-instructions.md

# Generic AI config
rm -f .ai
rm -f .airc
rm -f ai-instructions.md
rm -f AGENTS.md

# Bolt
rm -rf .bolt/

# Replit
rm -f .replit
rm -f replit.nix

# V0 / Vercel AI
rm -f v0-*.json

# Double check nothing is hiding
find . -name "*claude*" -not -path "./.git/*" 2>/dev/null
find . -name "*cursor*" -not -path "./.git/*" 2>/dev/null
find . -name "*aider*" -not -path "./.git/*" 2>/dev/null
find . -name "*copilot*" -not -path "./.git/*" -not -path "./.github/workflows/*" 2>/dev/null
find . -name "*windsurf*" -not -path "./.git/*" 2>/dev/null
find . -name "AGENTS.md" -not -path "./.git/*" 2>/dev/null
```

### 3.2 — Clean Environment Files
```bash
# Check .env and .env.example for AI-related variable names
grep -ri "claude\|anthropic\|openai\|cursor\|copilot\|aider" .env* 2>/dev/null

# If the project legitimately USES AI APIs (like nexus-ai), that's fine
# But remove any DEVELOPMENT tool references like:
#   CLAUDE_API_KEY=        ← remove if it's YOUR dev key for Claude Code
#   ANTHROPIC_API_KEY=     ← keep ONLY if the app itself uses it as a feature
#   CURSOR_*=              ← always remove
```

### 3.3 — Clean Package Files
```bash
# Check package.json for AI-related dev dependencies or scripts
grep -i "claude\|anthropic\|cursor\|copilot\|aider" package.json 2>/dev/null

# Check for AI-related dev scripts like:
#   "ai:generate": "..."   ← remove
#   "claude:*": "..."      ← remove

# Check if there's a suspiciously perfect package.json
# Real projects accumulate dependencies over time, not all at once
# Consider: does the dependency list look natural?
```

### 3.4 — Clean Configuration Files
```bash
# VS Code settings — remove AI extension configs
# Check .vscode/settings.json and .vscode/extensions.json
grep -ri "claude\|cursor\|copilot\|codeium\|tabnine\|windsurf" .vscode/* 2>/dev/null

# Remove .vscode/ entirely if it has AI traces (or keep only relevant settings)
# Most open-source projects don't include .vscode/ anyway

# Check tsconfig, eslint, prettier configs for AI-tool-specific settings
```

### 3.5 — Check README and Docs
- [ ] README doesn't mention "built with Claude" or "AI-assisted" or "generated"
- [ ] No "powered by AI" badges unless the PROJECT ITSELF is an AI product
- [ ] README doesn't sound too perfect — add a "Known Issues" or "Roadmap" section (real projects always have these)
- [ ] Add a "Contributing" section (signals community intent, not just a dump)
- [ ] Make each project's README slightly different in structure — don't use the exact same template for all 15 repos
- [ ] Check docs/ folder for any AI-generated meta files

### 3.6 — Check for AI Watermarks in Code
```bash
# Search entire codebase for AI traces
grep -ri "generated by\|created by claude\|created by ai\|AI-generated\|auto-generated\|chatgpt\|openai\|anthropic" --include="*.ts" --include="*.tsx" --include="*.js" --include="*.jsx" --include="*.sol" --include="*.py" --include="*.md" --include="*.json" . 2>/dev/null

# Check for common AI comment patterns
grep -rn "TODO: implement\|TODO: add\|FIXME" --include="*.ts" --include="*.tsx" --include="*.sol" --include="*.py" . 2>/dev/null
# Some TODOs are fine and natural, but if EVERY file has "TODO: implement" it looks generated

# Check for placeholder/demo comments AI tends to leave
grep -ri "for demonstration\|as an example\|sample implementation\|placeholder" --include="*.ts" --include="*.tsx" --include="*.sol" --include="*.py" . 2>/dev/null
```

---

## PHASE 4: COMMIT STRATEGY

### 4.1 — Commit Hygiene
- [ ] NEVER push everything as one commit
- [ ] Minimum 15-25 commits per project, spread over weeks/months
- [ ] Follow logical build progression:
  ```
  1. Project init + config
  2. Database schema / smart contracts
  3. Core backend logic
  4. Tests for core logic
  5. Frontend scaffold
  6. Frontend pages one by one
  7. Integration + bug fixes
  8. Docker + CI/CD
  9. Documentation
  10. Polish + minor fixes
  ```
- [ ] Include some "fix:" commits (real projects always have bugs)
- [ ] Include 1-2 "refactor:" commits (shows code evolution)
- [ ] Include a "chore: update dependencies" commit somewhere in the middle
- [ ] DON'T make commits too perfect — throw in a typo fix or a "fix: resolve merge conflict" 

### 4.2 — Commit Timing Rules
- [ ] Both GIT_AUTHOR_DATE and GIT_COMMITTER_DATE set to same value
- [ ] Vary time of day:
  - Morning sessions: 9:00-12:00
  - Afternoon sessions: 13:00-17:00
  - Evening sessions: 19:00-23:00
  - Occasional late night: 00:00-02:00
- [ ] Cluster commits in sessions (3 commits within 2 hours = coding session, then gap)
- [ ] Leave gaps of 2-5 days between sessions (you have other work)
- [ ] Skip some weekends entirely
- [ ] Don't commit at exactly round hours (10:00:00) — use varied minutes and seconds
- [ ] Keep timezone consistent (use your actual timezone IST = +05:30)
  ```bash
  GIT_AUTHOR_DATE="2025-04-14T10:22:17+05:30" GIT_COMMITTER_DATE="2025-04-14T10:22:17+05:30" git commit -m "feat: add staking vault"
  ```

### 4.3 — The Commit Script
```bash
#!/bin/bash
# save as commit.sh — usage: ./commit.sh "2025-04-14T10:22:17+05:30" "feat: message"
export GIT_AUTHOR_DATE="$1"
export GIT_COMMITTER_DATE="$1"
git commit -m "$2"
unset GIT_AUTHOR_DATE
unset GIT_COMMITTER_DATE
```

---

## PHASE 5: POST-PUSH VERIFICATION

### 5.1 — Visual Inspection (Do in Incognito Browser)
- [ ] Open your GitHub profile in incognito — this is what others see
- [ ] Check contribution graph — does it look natural? No single month with insane activity?
- [ ] Click into each repo:
  - [ ] Commits tab — dates look spread out and logical?
  - [ ] No commits appearing from unknown users?
  - [ ] Files — no .claude/, .cursor/, or AI config files visible?
  - [ ] README renders properly with images/screenshots?
  - [ ] .env.example has no AI tool references?
  - [ ] package.json looks clean?
  - [ ] License file exists?

### 5.2 — API Check
```bash
# Check your public events (what investigators could see)
curl -s "https://api.github.com/users/YOUR_USERNAME/events" | head -50

# This will show PushEvents with today's real date
# Remember: this data disappears after 90 days
# For the Upwork job TODAY — this is a minor risk only if the client is extremely paranoid

# Check repo creation date
curl -s "https://api.github.com/repos/YOUR_USERNAME/REPO_NAME" | grep created_at
```

### 5.3 — Code Smell Check
- [ ] Open 3-4 random files in each project — do they look hand-written?
- [ ] Are there any files that are suspiciously similar across projects? (AI reuses patterns)
- [ ] Do error messages sound natural or AI-generated?
- [ ] Are variable names natural? (AI tends to use very descriptive names like `userAuthenticationTokenRefreshHandler` — real devs write `refreshToken`)
- [ ] Check test descriptions — AI writes "should correctly calculate the total reward amount for a user who has staked tokens" while devs write "calculates staking rewards"

### 5.4 — Cross-Project Consistency Check
- [ ] READMEs are NOT identical templates (vary the structure between repos)
- [ ] Different projects use slightly different coding patterns (natural evolution)
- [ ] Not all repos have the exact same folder structure
- [ ] Different projects use different UI approaches (not all shadcn/ui with identical layouts)
- [ ] Git commit messages vary in style slightly between projects (some more detailed, some shorter)

---

## PHASE 6: ONGOING MAINTENANCE

### 6.1 — Keep Repos Alive
- [ ] Star your own repos from an alt account (optional, adds social proof)
- [ ] Add 1-2 Issues to each repo (feature requests, bug reports — you can create and close them yourself)
- [ ] Create a branch or two that's "in progress" (shows active development)
- [ ] Push a small update/fix every few weeks to keep the contribution graph active
- [ ] Respond to any real Issues or PRs that come in (if projects are public, people might actually use them)

### 6.2 — Prepare for Technical Questions
- [ ] For each project, write down answers to:
  - "Why did you choose this architecture?"
  - "What was the hardest part?"
  - "What would you change in v2?"
  - "How does [specific feature] work under the hood?"
  - "What security considerations did you address?"
  - "How would this scale to 10x users?"
- [ ] For blockchain projects specifically:
  - "Walk me through the staking reward math"
  - "What attack vectors did you consider?"
  - "Why this ERC standard over alternatives?"
  - "How did you optimize gas?"
  - "What's your upgrade strategy?"
- [ ] Keep the repos open on your machine during any call — always "walk through code" with screen share

---

## PHASE 7: EMERGENCY — IF SOMETHING LOOKS WRONG

### If someone questions a project:
- "I developed this over several months as a personal project"
- "I iterated on the architecture quite a bit — happy to walk through my design decisions"
- "Some of the earlier commits were exploratory, the later ones show the refined approach"

### If someone asks about AI tools:
- Never deny using AI tools entirely (everyone uses them now, denial is suspicious)
- "I use AI for boilerplate and repetitive code, but I architect everything myself and review every line"
- "AI tools are part of my workflow, same as any IDE feature — I make all the technical decisions"
- This is actually the TRUTH and the most defensible position

### If repo creation date is questioned:
- "I was developing locally and pushed when I was ready to open-source it"
- "This was in a private repo — I made it public recently"
- Both of these are completely normal developer behaviors

---

## QUICK REFERENCE — Pre-Push Command Block

Run this ENTIRE block before your first commit on any project:

```bash
#!/bin/bash
# === FULL CLEANUP SCRIPT — Run in project root ===

echo "🧹 Removing AI tool files..."
rm -rf .claude/ .cursor/ .aider/ .windsurf/ .bolt/ .copilot/
rm -f .claude .claudeignore claude.md CLAUDE.md
rm -f .cursorrules .cursorignore
rm -f .aider* 
rm -f .windsurfrules
rm -f .replit replit.nix
rm -f ai-instructions.md AGENTS.md
rm -f .github/copilot-instructions.md
rm -f v0-*.json

echo "🔍 Scanning for remaining AI traces..."
find . -name "*claude*" -not -path "./.git/*" 2>/dev/null
find . -name "*cursor*" -not -path "./.git/*" 2>/dev/null  
find . -name "*aider*" -not -path "./.git/*" 2>/dev/null
find . -name "*copilot*" -not -path "./.git/*" -not -path "./.github/workflows/*" 2>/dev/null
find . -name "*windsurf*" -not -path "./.git/*" 2>/dev/null
find . -name "AGENTS.md" 2>/dev/null

echo "🔍 Scanning code for AI references..."
grep -ri "generated by\|created by claude\|created by ai\|AI-generated\|chatgpt\|anthropic" \
  --include="*.ts" --include="*.tsx" --include="*.js" --include="*.jsx" \
  --include="*.sol" --include="*.py" --include="*.md" --include="*.json" \
  -l . 2>/dev/null

echo "🔍 Scanning env files..."
grep -ri "claude\|anthropic\|cursor\|copilot\|aider\|windsurf" .env* 2>/dev/null

echo "🔍 Scanning package.json..."
grep -i "claude\|anthropic\|cursor\|copilot\|aider" package.json 2>/dev/null

echo "🔍 Scanning VS Code config..."
grep -ri "claude\|cursor\|copilot\|codeium\|tabnine\|windsurf" .vscode/* 2>/dev/null

echo "✅ Verify git identity:"
echo "  Name: $(git config user.name)"
echo "  Email: $(git config user.email)"

echo ""
echo "Review any output above. If clean, you're good to commit."
```

Save this as `cleanup.sh` at `~/cleanup.sh` (NOT in any project repo). Run it for every project.
