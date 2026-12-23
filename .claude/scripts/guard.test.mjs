// Run: node .claude/scripts/guard.test.mjs
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const dir = mkdtempSync(join(tmpdir(), 'guard-')), git = (...a) => execFileSync('git', ['-c', 'user.name=t', '-c', 'user.email=t@example.com', ...a], { cwd: dir, stdio: 'ignore' })
const local = ['', 'Users', 'someone', 'x'].join('/'), trailer = 'Co-Authored' + '-By: Claude <x@example.com>'
const guard = command => spawnSync(process.execPath, [join(import.meta.dirname, 'guard.mjs')], { input: JSON.stringify({ tool_input: { command }, cwd: dir }), env: { ...process.env, CLAUDE_PROJECT_DIR: dir }, encoding: 'utf8' }).status
let bad = 0; const is = (name, want, command) => { const got = guard(command); if (got !== want) { bad++; console.error(`FAIL ${name}: exit ${got}, wanted ${want}`) } }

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
rmSync(dir, { recursive: true })
if (bad) process.exit(1); console.log('guard: 10 checks passed')
