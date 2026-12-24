// Run: node .claude/scripts/guard.test.mjs
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const dir = mkdtempSync(join(tmpdir(), 'guard-')), git = (...a) => execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', ...a], { cwd: dir, stdio: 'ignore' })
const local = ['', 'Users', 'someone', 'x'].join('/'), trailer = 'Co-Authored' + '-By: Claude <x@example.com>'
const guard = (command, cwd = dir) => spawnSync(process.execPath, [join(import.meta.dirname, 'guard.mjs')], { input: JSON.stringify({ tool_input: { command }, cwd }), env: { ...process.env, CLAUDE_PROJECT_DIR: cwd }, encoding: 'utf8' })
let bad = 0, ran = 0
const check = (name, ok, got) => { ran++; if (!ok) { bad++; console.error(`FAIL ${name}: ${got}`) } }
const is = (name, want, command, cwd) => { const { status } = guard(command, cwd); check(name, status === want, `exit ${status}, wanted ${want}`) }

git('init', '-q'); writeFileSync(join(dir, 'a.txt'), 'one\n'); git('add', '-A'); git('commit', '-qm', 'one')
writeFileSync(join(dir, '.private-words'), 'secret-name\n')
is('a plain commit passes', 0, 'git commit -m "Add a thing"')
is('other commands are ignored', 0, `ls ${local}`)
is('an attribution trailer is blocked', 2, `git commit -m "Add a thing\n\n${trailer}"`)
is('a private word is blocked', 2, 'gh pr create --title "Add Secret-Name"')
is('part of another word is not', 0, 'gh pr create --title "Add secret-names"')
is('commit and push together are blocked', 2, 'git commit -m "Add" && git push')
writeFileSync(join(dir, 'body.md'), `See ${local}\n`)
is('a body file is read', 2, 'gh pr create --title "Add" --body-file body.md')
is('where a body file sits does not matter', 0, `gh pr create --title "Add" --body-file ${local}`)
writeFileSync(join(dir, 'a.txt'), `one\n${local}\n`)
is('a changed file is read', 2, 'git commit -am "Change a"')
git('commit', '-qam', 'two')
is('a commit about to be pushed is read', 2, 'git push origin main')

// Every way text gets out, not only the common one.
is('a value without quotes is read', 2, 'gh pr create --title secret-name')
is('the message of commit -am is read', 2, 'git commit -am "Add secret-name"')
is('a gh api field is read', 2, "gh api repos/o/r/issues/1/comments -f body='about secret-name'")
is('a gh api field without quotes is read', 2, 'gh api repos/o/r/issues/1/comments --field body=secret-name')
is('a gh api input file is read', 2, 'gh api repos/o/r/issues/1/comments --input body.md')
is('a gh api field from a file is read', 2, 'gh api repos/o/r/issues/1/comments -F body=@body.md')
is('a gh api call that only reads passes', 0, 'gh api repos/o/secret-name/issues')
is('a squash message is read', 2, 'gh pr merge 1 --squash --body "secret-name"')
is('a closing comment is read', 2, 'gh issue close 1 --comment "secret-name"')
git('rm', '-q', '--cached', '--ignore-unmatch', 'body.md'); rmSync(join(dir, 'body.md')); git('update-ref', 'refs/remotes/origin/main', 'HEAD') // what is there counts as published
writeFileSync(join(dir, 'new.txt'), 'secret-name\n')
is('a new file added and committed in one command is read', 2, 'git add -A && git commit -m "Add"')
is('a new file left out of the commit is not', 0, 'git commit -m "Add"')
rmSync(join(dir, 'new.txt'))

// Another worktree: its changes are the ones read, and the words are found from there too.
const other = join(dir, 'other'); git('worktree', 'add', '-q', '-b', 'other', other)
is('words are shared between worktrees', 2, 'gh pr create --title "secret-name"', other)
writeFileSync(join(other, 'a.txt'), 'secret-name\n')
is('git -C reads that worktree', 2, `git -C ${other} commit -am "Change a"`)
is('cd reads that worktree', 2, `cd "${other}" && git commit -am "Change a"`)
execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', 'commit', '-qam', 'three'], { cwd: other })
is('a push from that worktree is read', 2, `git -C ${other} push origin other`)

// No list is not the same as nothing private.
rmSync(join(dir, '.private-words'))
const none = guard('gh pr create --title "Add"')
check('a missing word list is said out loud', none.status === 0 && /private-words/.test(JSON.parse(none.stdout || '{}').systemMessage ?? ''), `exit ${none.status}, said ${none.stdout || 'nothing'}`)
rmSync(dir, { recursive: true })
if (bad) process.exit(1); console.log(`guard: ${ran} checks passed`)
