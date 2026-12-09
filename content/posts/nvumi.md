---
title: "nvumi: natural language maths in a neovim scratch buffer"
date: 2026-04-12
description: "my first neovim plugin, and somehow my most starred repo"
tags: ["neovim", "lua", "nvumi"]
draft: false
---

[numi](https://numi.app) was one of the earliest menu bar apps I had on my first macbook pro, back in like 2010, and I've always liked it. Fast forward a lot of years and I've become a bit of a neovim obsessive, and I wanted to try building my own plugins. Putting numi in neovim was the first idea that came to me, mostly because numi also has a cli, which made me think there must be a way to connect the two.

The other big inspiration was the scratch buffer in folke's [snacks.nvim](https://github.com/folke/snacks.nvim/blob/main/docs/scratch.md) (folke being the creator of lazyvim). Those scratch buffers let you write some lua, hit `<CR>` and see it evaluated inline. I wanted that same feel, but for natural language maths.

[nvumi](https://github.com/josephburgess/nvumi) is a small neovim plugin that wraps the [numi](https://github.com/nikolaeu/numi) natural language calculator in a scratch buffer. You type things like `20 inches in cm` or `today + 3 weeks` and the answer shows up next to the line as you type. The [numi wiki](https://github.com/nikolaeu/numi/wiki) has the full list of what it understands (units, currencies, dates, variables and so on). It was my first go at a neovim plugin and, somewhat to my surprise, it's now my most starred repo by a long way!

## how it works

The plugin itself doesn't do any maths. numi ships a cli (`numi-cli`) so nvumi just shells out to it, once per line, with `jobstart`:

```lua
function M.run_numi(expr, callback)
  if not check_executable() then return end
  local gen = state.eval_gen
  vim.fn.jobstart({ "numi-cli", expr }, {
    stdout_buffered = true,
    on_stdout = function(_, data)
      vim.schedule(function()
        if state.is_current_gen(gen) then callback(data) end
      end)
    end,
  })
end
```

The answers are drawn with extmarks, so they're virtual text and never actually end up in the buffer. That means you can yank, edit and delete lines without the results getting in the way. There's two modes, `inline` at the end of the line or `newline` underneath it:

```lua
vim.api.nvim_buf_set_extmark(ctx.buf, ns, line_index, 0, {
  virt_lines = { { { ctx.opts.prefix .. result, "Comment" } } },
})
```

I found extmarks really nice to work with tbh. Once you get the namespace idea (clear the namespace for a line, set a new mark) the rest falls into place.

## live updates

Originally you had to press `<CR>` to evaluate the buffer. Live updates while typing came a few days later, with a small debounce so it isn't spawning a `numi-cli` process on every key press:

```lua
function M.debounce(ms, fn)
  local timer = vim.uv.new_timer()
  return function(...)
    local args = { ... }
    timer:stop()
    timer:start(ms, 0, function()
      timer:stop()
      vim.schedule(function()
        fn(unpack(args))
      end)
    end)
  end
end
```

This worked fine for ages but there was a small bug that took me a while to spot. Each line is its own async job, so if you typed quickly (or hit `R` to reset) an old job could finish after a newer one and paint a stale answer back onto the buffer. Over easter I finally fixed it with a generation counter. Every run of the buffer bumps `eval_gen`, each job remembers the generation it started in, and the callback just bails if the buffer has moved on since. Very simple, and I should have done it from the start!

## things on top of numi

Once the basics worked I kept adding bits that numi-cli doesn't do by itself:

- **variables**: `x = 20 inches in cm` and then `x * 5` further down
- **custom conversions**: your own units with a base unit and a ratio, inspired by the numi desktop app's plugins
- **custom functions**: lua functions with aliases, so `flip()` can be a coin flip
- **`{}` evaluations**: anything in braces is evaluated first and substituted in, so `{10+20} mph in kmh` works

```text
x = 20 inches in cm
y = 5000
x * y
{10+20} mph in kmh
```

## what's next

Nothing major really... I'm pretty happy with where it is for now. The main thing is keeping an eye on neovim releases so it doesn't get nailed by a breaking change in the api, but otherwise it does what I wanted it to do.
