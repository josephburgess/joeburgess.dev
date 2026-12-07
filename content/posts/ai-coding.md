---
title: "some thoughts on coding with ai"
date: 2026-12-07
description: "how I use claude without letting it take over the codebase"
tags: ["ai", "claude"]
draft: false
---

I've been using [claude code](https://claude.com/claude-code) as part of my daily workflow for a while now (despite holding off for as long as I could, as someone that wasn't done learning the muscle memory that comes with writing code by hand!) both for side projects - like this site - and at work. There's lots that I like about it, but plenty that I really hate. I wanted to write down how I actually use it as I've had to think hard about ways to limit the things I hate and how I maintain some level of friction so that my brain doesn't completely atrophy.

## sometimes the web ui is better

This might sound backwards but I still sometimes purposely use the claude web ui instead of claude code. Chatting through problems feels like a really natural way to understand the problem and potential solutions, and manually reading the suggested code and snipping the bits you want to use is slower, but that extra friction keeps the codebase and the domain a bit more front of mind. When claude code does all of the reading and editing of files for me it feels too hands off. I can end up with 'working' code that I don't really know, which can be fine on a side project where you just want something that works quickly, but not fine when I need to explain functionality to colleagues or figure out why something broke.

There's some actual research behind this feeling too. Anthropic ran a [randomised trial](https://www.anthropic.com/research/AI-assistance-coding-skills) where developers learnt a new python library either with an AI assistant or by hand. The AI group scored 50% on a quiz about the library afterwards, against 67% for the hand coders, and they weren't even significantly faster. The interesting bit is that *how* people used it mattered more than whether they did: the ones who asked conceptual questions held on to the knowledge, the ones who just let it write the code scored the lowest. That's pretty much the web ui vs claude code split for me.

## small chunks committed manually

When I do use claude code I have it work in small increments that I can review, run and commit myself. For this site's redesign I wrote a short handoff with the increments listed out (new layout, blog posts on the home page, the silly little spotify widget, the 404 page...) and the rule was to stop after each one so I could look at the diff before moving on.

It's slower than letting it rip through the whole thing in one go, but each diff is small enough to actually read, and the git history ends up making sense as well.

## too much code

The thing that makes it worse is that it writes too much. It loves to handle every edge case it can think of, including lots of scenarios that never happen in production, and every one of those is more lines for me or colleagues to review. More LOC makes the review tougher and can actually slow the team down and ruin morale. The engineers on my team love problem solving but are getting really burned out by mammoth slop PRs with hundreds of small one-time-use helpers taking up most of their workday.

It's not just my team either. A [survey of 322 developers](https://arxiv.org/pdf/2611.18939) found that AI-authored PRs push the cost onto the reviewer (bigger PRs, more of them, and less clear intent) and that leads to fatigue and shallow reviews. Which is the worst outcome really: the code got written faster, and then nobody properly read it.

I've ended up with rules in my `CLAUDE.md` for this, e.g.:

```markdown
- Handle the cases that occur now, not hypothetical ones. Before you add
  code for an edge case, ask if it occurs in production.
- If you can't figure that out then write me a query for the production database
  so I can check the numbers myself and make a judgment call.
- If the data shows the case does not occur, do not handle it. Tell me
  which edge cases you skipped and why.
```

## simplified technical english

I also have claude write in [ASD-STE100](https://www.asd-ste100.org) Simplified Technical English. It's a controlled language that was made for aircraft maintenance docs so it works really well as a guideline for technical conversations/output! It keeps the chat to short sentences, active voice, one word for one meaning. I stuck the rules in my `CLAUDE.md` and make sure its applied to not just the code but the conversation replies, tickets I get it to write, etc.

A few of them:

```markdown
- Use only approved STE words, technical names and technical verbs.
- Use one word for one meaning. Do not use synonyms for the same thing.
- Write short sentences: 20 words maximum for procedures, 25 words maximum for descriptions.
- Use the active voice.
- Do not use -ing forms as verbs or nouns, except in technical names.
- Do not use hedge words, such as "probably", "arguably" or "worth noting".
```

The core reason for this approach is that I really dislike how verbose claude is. It's verbose in its replies, in the code it writes and in its comments. It also loves using weird verbs and nouns, and they end up getting swapped around in the code, especially with several people with different agentic coding setups working in the same domain... Suddenly you find there's five different words for the same thing, or the same word means three different things depending on where you look. I have started referring to this as `Metaphor Creep` and the STE prompts have really cut down on this.

On the naming side I also use Matt Pocock's `grill-with-docs` skill, plus some hooks so that claude always checks the `GLOSSARY.md` before it writes code, and adds any new terms to it as we settle on them. That way the terms are set in stone and the code (and claude) keeps using the same ones.

The glossary hook is pretty simple. The first time claude tries to edit code under a folder with a `GLOSSARY.md`, the hook blocks the edit and sends back this instead:

```text
glossary-check: read GLOSSARY.md before you edit code under its folder.
Use its terms in names, comments and messages. If the change adds a domain
term that is not in it, add the term to the glossary in the same change.
Then do the edit again.
```

Once it has read the glossary, the edits go through as normal.

## side projects vs work

Agentic coding of course helps me build things I couldn't have done in anywhere near the amount of time I have. A lot of this site's refresh would have sat on a todo list for months while trying to balance it with my day job otherwise.

But using it in old production codebases at work is a completely different thing to little side projects. Our monolith has around 300k commits behind it. It has standards and patterns that people care about (and are rightly attached to), and everything I ship still needs to to be read and understood by someone else on the team and I want to be proud of what they read. There's beauty in simplicity... Accounting for every edge case and peppering files with hundreds of small private helpers feels messy and unnecessary.

That history is exactly what claude doesn't have. On a side project it builds the context as it goes. In a codebase as old as ours however the reason something looks weird is usually a decision someone made years ago. Agents in brownfield code can produce something that "works" but with the wrong design. This is also where the edge case problem bites hardest, because a 300k commit codebase genuinely does have some strange edge cases but claude rarely gets them right (hence the rule to go and check the production data first).

## still figuring it out

The most humbling study I came across was [METR's](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/): experienced open source developers were 19% *slower* with AI tools on their own repos, but afterwards they believed they'd been 20% faster. Even [Simon Willison](https://simonwillison.net/2025/Mar/19/vibe-coding/), whose rule is to never commit code he couldn't explain to someone else, [admitted this year](https://simonwillison.net/2026/May/6/vibe-coding-and-agentic-engineering) that he'd started skipping review. If the feeling of speed is unreliable and even the most disciplined people slip, I don't trust myself to just remember to be careful. That's why I stick the rules in `CLAUDE.md` and write hooks, so I don't have to remember them!

But the rules aren't really about getting the most out of ai coding... They're about getting the most out of me while using it, retaining some of the joy of coding and problem solving, while avoiding some of the pitfalls. And they make the whole experience more enjoyable for me and the people reviewing my PRs.
