#!/usr/bin/env node
// PreToolUse guard for a public repository. It stops a commit, push or GitHub post that carries
// agent-session links, AI attribution, local paths, or a word listed in .private-words.
// Exit 2 blocks. If the guard cannot check something it lets the call through and says so on screen.
import { execFileSync } from 'node:child_process'
import { existsSync, readFileSync } from 'node:fs'
import { homedir } from 'node:os'
import { join, resolve } from 'node:path'

const RULES = [
  ['a link to an agent session', /claude\.ai\/code\/session/i],
  ['an agent session trailer', /^\s*Claude-Session:/im],
  ['AI attribution', /^\s*Co-Authored-By:.*(claude|anthropic|copilot|gpt|gemini)|generated (with|by) \[?claude/im],
  ['a local path', /\/(Users|home)\/(?!runner\b|you\b|me\b|dev\b)[a-z][\w.-]*\/|\/private\/tmp\/|\b[A-Z]:\\Users\\/],
]
const WORDS = '.private-words'
const ARG = `((?:"(?:[^"\\\\]|\\\\.)*"|'[^']*'|[^\\s;&|"'])+)` // one shell word, quoted or not
const bare = a => a.replace(/"((?:[^"\\]|\\.)*)"|'([^']*)'/g, (_, d, s) => d ?? s)

const unchecked = [] // shown to the user and the agent, because plain stderr is not when the call goes through
const pass = () => {
  if (unchecked.length) { const m = `Publishing guard: ${unchecked.join('; ')}.`; console.log(JSON.stringify({ systemMessage: m, hookSpecificOutput: { hookEventName: 'PreToolUse', additionalContext: m } })) }
  process.exit(0)
}

try {
  const { tool_input, cwd } = JSON.parse(readFileSync(0, 'utf8'))
  const cmd = tool_input?.command ?? ''
  const api = /\bgh\s+api\b/.test(cmd) && /\s(-f|-F|--field|--raw-field|--input|-X|--method)\b/.test(cmd) // without these it only reads
  const posts = api || /\bgh\s+(pr|issue|release)\s+(create|edit|comment|review|merge|close|reopen)\b/.test(cmd)
  const commits = /\bgit\b[^|;&]*\scommit\b/.test(cmd), pushes = /\bgit\b[^|;&]*\spush\b/.test(cmd)
  if (!posts && !commits && !pushes) process.exit(0)
  if (commits && pushes) { console.error('Blocked: commit and push in separate commands, so the commit can be checked before it is public.'); process.exit(2) }

  // The folder the command really works in: after any cd, and with git -C.
  const root = process.env.CLAUDE_PROJECT_DIR ?? cwd ?? process.cwd()
  let at = cwd ?? root
  const enter = m => { const d = m && resolve(at, bare(m[1]).replace(/^~(?=\/|$)/, homedir())); if (d && existsSync(d)) at = d }
  for (const part of cmd.split(/&&|\|\||[;\n]/)) {
    enter(part.match(new RegExp(`^\\s*cd\\s+${ARG}`)))
    if (/\bgit\b.*\s(commit|push)\b/.test(part)) { enter(part.match(new RegExp(`\\bgit\\s+-C\\s+${ARG}`))); break }
  }
  const git = (...a) => { try { return execFileSync('git', a, { cwd: at, encoding: 'utf8', maxBuffer: 64e6, stdio: ['ignore', 'pipe', 'ignore'] }) } catch { return '' } }
  const added = d => d.split('\n').filter(l => l.startsWith('+') && !l.startsWith('+++')).map(l => l.slice(1)).join('\n')

  // Git ignores the word list, so a new worktree has none. Any worktree of this repository may hold it.
  const trees = [...git('worktree', 'list', '--porcelain').matchAll(/^worktree (.*)$/gm)].map(m => m[1])
  const lists = [...new Set([root, at, ...trees])].map(d => join(d, WORDS)).filter(f => existsSync(f))
  if (!lists.length) unchecked.push(`no ${WORDS} in any worktree, so private words were not checked`)
  const words = new Set(lists.flatMap(f => readFileSync(f, 'utf8').split('\n')).map(w => w.trim()).filter(Boolean))
  const rules = [...RULES, ...[...words].map(w => ['a private word', new RegExp(`(?<![\\w-])${w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}(?![\\w-])`, 'i')])]

  const texts = []
  const read = f => { if (f === '-') return; try { texts.push([`the file ${f}`, readFileSync(resolve(at, f), 'utf8')]) } catch { unchecked.push(`could not read ${f}, so it was not checked`) } }
  if (posts || commits) {
    let inline = cmd; const said = [] // where a body file sits is not part of what is published
    const take = (flags, use) => { for (const m of cmd.matchAll(new RegExp(`\\s(?:${flags})\\s*${ARG}`, 'g'))) { inline = inline.replace(m[0], ' '); use(bare(m[1])) } }
    if (api) {
      take('--input[= ]', read)
      take('(?:--raw-field|--field)[= ]|-[fF]', v => { const f = v.match(/^[^=]*=@(.+)$/s); f ? read(f[1]) : said.push(v) })
    } else take('(?:--body-file|--notes-file|--file)[= ]|-F', read)
    for (const m of inline.matchAll(new RegExp(`\\s(?:(?:--message|--title|--subject|--body|--notes|--comment)[= ]|-[a-zA-Z]*m|-[tbnc])\\s*${ARG}`, 'g'))) said.push(bare(m[1]))
    texts.push(['the text of this command', said.join('\n') + '\n' + (inline.match(/<<[\s\S]*/)?.[0] ?? '')])
  }
  if (commits) {
    texts.push(['the changes to commit', added(git('diff', 'HEAD', '--no-color', '--no-ext-diff'))])
    if (/\bgit\b[^|;&]*\sadd\b/.test(cmd)) for (const f of git('ls-files', '--others', '--exclude-standard', '-z').split('\0')) if (f && !f.endsWith('/') && f !== WORDS) read(f) // not in the diff until it is added
  }
  if (pushes) { const log = git('log', '-p', '--no-color', '--no-ext-diff', '--format=%B', 'HEAD', '--not', '--remotes'); texts.push(['the commits to push', log.split('\n').filter(l => !/^[-+ @]|^diff |^index /.test(l)).join('\n') + '\n' + added(log)]) }

  const found = texts.flatMap(([where, t]) => rules.filter(([, re]) => re.test(t)).map(([what, re]) => `${where} has ${what}: ${t.match(re)[0].trim().slice(0, 60)}`))
  if (found.length) { console.error(`Blocked: this repository is public.\n${found.map(f => '  - ' + f).join('\n')}\nFix the text, then run it again.`); process.exit(2) }
} catch (e) { unchecked.push(`did not run (${e.message}), so nothing was checked`) }
pass()
