#!/usr/bin/env node
// PreToolUse guard for a public repository. It stops a commit, push or GitHub post that carries
// agent-session links, AI attribution, local paths, or a word listed in .private-words.
// Exit 2 blocks. If the guard itself fails it lets the call through and says so.
import { execFileSync } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { resolve } from 'node:path'

const RULES = [
  ['a link to an agent session', /claude\.ai\/code\/session/i],
  ['an agent session trailer', /^\s*Claude-Session:/im],
  ['AI attribution', /^\s*Co-Authored-By:.*(claude|anthropic|copilot|gpt|gemini)|generated (with|by) \[?claude/im],
  ['a local path', /\/(Users|home)\/(?!runner\b|you\b|me\b|dev\b)[a-z][\w.-]*\/|\/private\/tmp\/|\b[A-Z]:\\Users\\/],
]

try {
  const { tool_input, cwd } = JSON.parse(readFileSync(0, 'utf8'))
  const cmd = tool_input?.command ?? ''
  const posts = /\bgh\s+(pr|issue|release)\s+(create|edit|comment|review)\b/.test(cmd)
  const commits = /\bgit\b[^|;&]*\scommit\b/.test(cmd), pushes = /\bgit\b[^|;&]*\spush\b/.test(cmd)
  if (!posts && !commits && !pushes) process.exit(0)
  if (commits && pushes) { console.error('Blocked: commit and push in separate commands, so the commit can be checked before it is public.'); process.exit(2) }

  const root = process.env.CLAUDE_PROJECT_DIR ?? cwd ?? process.cwd(), at = cwd ?? root
  const git = (...a) => { try { return execFileSync('git', a, { cwd: at, encoding: 'utf8', maxBuffer: 64e6, stdio: ['ignore', 'pipe', 'ignore'] }) } catch { return '' } }
  const added = d => d.split('\n').filter(l => l.startsWith('+') && !l.startsWith('+++')).map(l => l.slice(1)).join('\n')
  const words = resolve(root, '.private-words')
  const rules = [...RULES, ...(existsSync(words) ? readFileSync(words, 'utf8').split('\n').map(w => w.trim()).filter(Boolean).map(w => ['a private word', new RegExp(`(?<![\\w-])${w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}(?![\\w-])`, 'i')]) : [])]

  const texts = []
  if (posts || commits) {
    let inline = cmd // where a body file sits is not part of what is published
    for (const m of cmd.matchAll(/(?:--body-file|--notes-file|--file|-F)[= ]\s*(?:"([^"]+)"|'([^']+)'|(\S+))/g)) {
      const f = m[1] ?? m[2] ?? m[3]; inline = inline.replace(m[0], ' ')
      if (f === '-') continue
      try { texts.push([`the file ${f}`, readFileSync(resolve(at, f), 'utf8')]) } catch { console.error(`guard: could not read ${f}, so it was not checked`) }
    }
    const said = [...inline.matchAll(/(?:--message|--title|--body|--notes|-m|-t|-b|-n)[= ]\s*("(?:[^"\\]|\\.)*"|'[^']*')/g)].map(m => m[1].slice(1, -1)).join('\n')
    texts.push(['the text of this command', said + (inline.match(/<<[\s\S]*/)?.[0] ?? '')])
  }
  if (commits) texts.push(['the changes to commit', added(git('diff', 'HEAD', '--no-color', '--no-ext-diff'))])
  if (pushes) { const log = git('log', '-p', '--no-color', '--no-ext-diff', '--format=%B', 'HEAD', '--not', '--remotes'); texts.push(['the commits to push', log.split('\n').filter(l => !/^[-+ @]|^diff |^index /.test(l)).join('\n') + '\n' + added(log)]) }

  const found = texts.flatMap(([where, t]) => rules.filter(([, re]) => re.test(t)).map(([what, re]) => `${where} has ${what}: ${t.match(re)[0].trim().slice(0, 60)}`))
  if (found.length) { console.error(`Blocked: this repository is public.\n${found.map(f => '  - ' + f).join('\n')}\nFix the text, then run it again.`); process.exit(2) }
} catch (e) { console.error(`guard: did not run (${e.message}), nothing was checked`) }
