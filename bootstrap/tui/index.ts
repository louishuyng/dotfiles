// Setup screen for bootstrap/setup.sh. It only chooses tasks and shows output;
// every change to the machine is made by the engine it spawns.
import { spawn, spawnSync } from 'node:child_process'
import { BoxRenderable, StyledText, TextRenderable, createCliRenderer, fg, type CliRenderer, type KeyEvent } from '@opentui/core'

export type Task = { id: string; label: string }
export type Engine = {
  list(): Promise<Task[]>
  run(args: string[], onLine: (line: string) => void): { done: Promise<number>; stop(): void }
}
export type Options = {
  platform: string
  linksOnly?: boolean
  backup?: boolean
  // Caches administrator access before packages install; false cancels the apply.
  authorize?: () => Promise<boolean>
}

const color = { text: '#cdd6f4', dim: '#6c7086', accent: '#a6e3a1', info: '#89dceb', warn: '#f9e2af', bad: '#f38ba8' }
const spinner = ['⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏']
type Status = 'pending' | 'running' | 'done' | 'failed'
type Line = [text: string, tone?: string]

function tone(line: string): string {
  if (line.includes('[FAIL]') || line.includes('[CANCELLED]')) return color.bad
  if (line.includes('[OK]')) return color.accent
  if (line.includes('Conflict')) return color.warn
  if (/^\s+(\+ |\[\d+\/\d+\])/.test(line)) return color.info
  if (/^\s+\$ /.test(line)) return color.dim
  return color.text
}
const styled = (lines: Line[]) => new StyledText(lines.map(([text, tint], i) => fg(tint ?? color.text)(text + (i < lines.length - 1 ? '\n' : ''))))

export function runApp(renderer: CliRenderer, engine: Engine, options: Options): Promise<number> {
  let view: 'select' | 'review' | 'apply' = 'select'
  let tasks: Task[] = []
  let cursor = 0
  let top = 0
  const chosen = new Set<string>()
  let linksOnly = options.linksOnly ?? false
  let backup = options.backup ?? false
  let log: string[] = []
  let scrollBack = 0
  let conflicts = 0
  let busy = false
  let note = ''
  let exitCode: number | null = null
  let job: ReturnType<Engine['run']> | null = null
  let frame = 0
  let tick: ReturnType<typeof setInterval> | undefined
  const status = new Map<string, Status>()
  let finish: (code: number) => void = () => {}

  const text = (id: string) => new TextRenderable(renderer, { id, content: '', wrapMode: 'none', truncate: true })
  const header = new BoxRenderable(renderer, { id: 'header', border: true, borderStyle: 'rounded', borderColor: color.dim, paddingLeft: 1, paddingRight: 1, flexShrink: 0 })
  const headerText = text('header-text')
  const body = new BoxRenderable(renderer, { id: 'body', flexDirection: 'row', flexGrow: 1 })
  const left = new BoxRenderable(renderer, { id: 'left', border: true, borderStyle: 'rounded', borderColor: color.dim, titleColor: color.accent, paddingLeft: 1, paddingRight: 1 })
  const leftText = text('left-text')
  const right = new BoxRenderable(renderer, { id: 'right', border: true, borderStyle: 'rounded', borderColor: color.dim, titleColor: color.accent, paddingLeft: 1, paddingRight: 1 })
  const rightText = text('right-text')
  const footer = text('footer')
  header.add(headerText)
  left.add(leftText)
  right.add(rightText)
  body.add(left)
  body.add(right)
  renderer.root.add(header)
  renderer.root.add(body)
  renderer.root.add(footer)

  const rows = () => Math.max(1, renderer.height - 6) // header 3 + footer 1 + pane borders 2
  const selected = () => tasks.filter((task) => chosen.has(task.id))
  const flags = () => [...(linksOnly ? ['--links-only'] : []), ...(backup ? ['--backup'] : [])]
  const check = (on: boolean) => (on ? '[x]' : '[ ]')

  function render() {
    const steps = ['select', 'review', 'apply'].map((step, i) => fg(step === view ? color.accent : color.dim)(`${i + 1} ${step[0].toUpperCase()}${step.slice(1)}${i < 2 ? '  ›  ' : ''}`))
    headerText.content = new StyledText([fg(color.text)(`DOTFILES / ${options.platform}    `), ...steps])
    const height = rows()

    if (view === 'select') {
      left.width = renderer.width - 38
      right.width = 38
      left.title = ` Tasks ${chosen.size}/${tasks.length} `
      right.title = ' Options '
      if (cursor < top) top = cursor
      if (cursor >= top + height) top = cursor - height + 1
      const pad = Math.max(...tasks.map((task) => task.id.length), 0)
      leftText.content = styled(
        tasks.slice(top, top + height).map((task, i): Line => {
          const here = top + i === cursor
          return [`${here ? '❯' : ' '} ${check(chosen.has(task.id))} ${task.id.padEnd(pad)}  ${task.label}`, here ? color.accent : chosen.has(task.id) ? color.text : color.dim]
        }),
      )
      rightText.content = styled([
        [`${check(linksOnly)} l  Links only`, linksOnly ? color.accent : color.text],
        ['    Link configs, install nothing', color.dim],
        [''],
        [`${check(backup)} b  Back up conflicts`, backup ? color.accent : color.text],
        ['    Move existing configs to a', color.dim],
        ['    dated backup, then link', color.dim],
        [''],
        ['Nothing changes before Apply.', color.dim],
      ])
      footer.content = styled([[note || ' ↑↓ move   space toggle   a all   enter review   q quit', note ? color.warn : color.dim]])
      return
    }

    left.width = 26
    right.width = renderer.width - 26
    left.title = ` Tasks ${selected().length} `
    right.title = view === 'review' ? ' Plan (dry run) ' : ' Log '
    leftText.content = styled(
      selected().map((task): Line => {
        const state = status.get(task.id) ?? 'pending'
        if (view === 'review') return [`• ${task.id}`]
        if (state === 'done') return [`✔ ${task.id}`, color.accent]
        if (state === 'failed') return [`✖ ${task.id}`, color.bad]
        if (state === 'running') return [`${spinner[frame % spinner.length]} ${task.id}`, color.info]
        return [`○ ${task.id}`, color.dim]
      }),
    )
    scrollBack = Math.max(0, Math.min(scrollBack, log.length - height))
    const end = log.length - scrollBack
    rightText.content = styled(log.slice(Math.max(0, end - height), end).map((line): Line => [line, tone(line)]))

    let hint = ' ↑↓ scroll   '
    let tint = color.dim
    if (view === 'review') {
      if (busy) hint = ' Previewing…'
      else if (exitCode) (hint = ' Preview failed.   esc back   q quit'), (tint = color.bad)
      else if (conflicts > 0 && !backup) (hint = ` ${conflicts} existing config(s) in the way.   b back them up   esc back   q quit`), (tint = color.warn)
      else hint += `enter apply${linksOnly ? ' (links only)' : ''}   b backup ${backup ? 'on' : 'off'}   esc back   q quit`
    } else if (busy) hint += 'ctrl+c stop'
    else if (exitCode === 0) (hint = ' Setup complete.   q quit'), (tint = color.accent)
    else (hint = ` Failed (exit ${exitCode}); completed tasks remain applied. The retry command is in the log.   q quit`), (tint = color.bad)
    footer.content = styled([[note || hint, note ? color.warn : tint]])
  }

  function start(args: string[], onLine: (line: string) => void, onDone: (code: number) => void) {
    log = []
    scrollBack = 0
    busy = true
    exitCode = null
    note = ''
    job = engine.run(args, (line) => {
      log.push(line)
      if (log.length > 5000) log.shift()
      if (scrollBack > 0) scrollBack++ // keep the viewed lines in place while new ones arrive
      onLine(line)
      render()
    })
    job.done.then((code) => {
      busy = false
      job = null
      exitCode = code
      onDone(code)
      render()
    })
    render()
  }

  function review() {
    view = 'review'
    conflicts = 0
    start(
      ['--tasks', selected().map((task) => task.id).join(','), '--dry-run', ...flags()],
      (line) => {
        const found = line.match(/Conflicts: (\d+)/)
        if (found) conflicts = Number(found[1])
      },
      () => {},
    )
  }

  async function apply() {
    if (!linksOnly && options.authorize && !(await options.authorize())) {
      note = ' Administrator access was not granted. Nothing changed.'
      return render()
    }
    view = 'apply'
    status.clear()
    let current = ''
    tick = setInterval(() => (frame++, render()), 100)
    start(
      ['--tasks', selected().map((task) => task.id).join(','), '--yes', ...flags()],
      (line) => {
        const begun = line.match(/^\s+\[\d+\/\d+\] (\S+)/)
        if (begun) status.set((current = begun[1]), 'running')
        const ended = line.match(/^\s+\[OK\] (\S+) complete/)
        if (ended) status.set(ended[1], 'done')
      },
      (code) => {
        clearInterval(tick)
        if (code !== 0 && current && status.get(current) === 'running') status.set(current, 'failed')
      },
    )
  }

  function onKey(key: KeyEvent) {
    if (key.ctrl && key.name === 'c') {
      job?.stop()
      return finish(130)
    }
    note = ''
    const name = key.name
    if (name === 'q' && !busy) return finish(view === 'apply' ? (exitCode ?? 0) : 0)

    if (view === 'select') {
      if (name === 'up' || name === 'k') cursor = Math.max(0, cursor - 1)
      else if (name === 'down' || name === 'j') cursor = Math.min(tasks.length - 1, cursor + 1)
      else if (name === 'space') chosen.has(tasks[cursor].id) ? chosen.delete(tasks[cursor].id) : chosen.add(tasks[cursor].id)
      else if (name === 'a') chosen.size === tasks.length ? chosen.clear() : tasks.forEach((task) => chosen.add(task.id))
      else if (name === 'l') linksOnly = !linksOnly
      else if (name === 'b') backup = !backup
      else if (name === 'escape') return finish(0)
      else if (name === 'return') {
        if (chosen.size > 0) return review()
        note = ' Select at least one task with space.'
      }
      return render()
    }

    const page = rows() - 1
    if (name === 'up' || name === 'k') scrollBack++
    else if (name === 'down' || name === 'j') scrollBack--
    else if (name === 'pageup') scrollBack += page
    else if (name === 'pagedown') scrollBack -= page
    else if (view === 'review' && !busy) {
      if (name === 'escape') view = 'select'
      else if (name === 'b') return (backup = !backup), review()
      else if (name === 'return' && exitCode === 0 && (conflicts === 0 || backup)) return void apply()
    }
    render()
  }

  return new Promise<number>((resolve) => {
    finish = (code) => {
      clearInterval(tick)
      renderer.keyInput.off('keypress', onKey)
      resolve(code)
    }
    renderer.keyInput.on('keypress', onKey)
    renderer.on('resize', render)
    engine.list().then((found) => {
      tasks = found
      found.slice(0, 5).forEach((task) => chosen.add(task.id)) // the everyday core set
      render()
    })
  })
}

function shellEngine(setup: string, platform: string): Engine {
  const command = (args: string[]) => spawn('/bin/bash', [setup, platform, ...args], { stdio: ['ignore', 'pipe', 'pipe'] })
  return {
    list: () =>
      new Promise((resolve, reject) => {
        let out = ''
        const child = command(['--list'])
        child.stdout.on('data', (chunk) => (out += chunk))
        child.on('close', (code) => {
          if (code !== 0) return reject(new Error(`setup.sh --list exited ${code}`))
          resolve(out.split('\n').filter(Boolean).map((line) => ({ id: line.split(' | ')[0], label: line.split(' | ').slice(1).join(' | ') })))
        })
      }),
    run(args, onLine) {
      const child = command(args)
      for (const stream of [child.stdout, child.stderr]) {
        let rest = ''
        stream.on('data', (chunk) => {
          // Package managers redraw progress with \r and colour codes; keep plain lines.
          const parts = (rest + String(chunk).replace(/\x1b\[[0-9;?]*[A-Za-z]/g, '')).split(/\r?\n|\r/)
          rest = parts.pop() ?? ''
          parts.forEach(onLine)
        })
        stream.on('end', () => rest && onLine(rest))
      }
      return { done: new Promise((resolve) => child.on('close', (code) => resolve(code ?? 130))), stop: () => child.kill('SIGINT') }
    },
  }
}

if (import.meta.main) {
  const [setup, platform, ...rest] = process.argv.slice(2)
  const renderer = await createCliRenderer({ exitOnCtrlC: false })
  let keepAlive: ReturnType<typeof setInterval> | undefined
  const code = await runApp(renderer, shellEngine(setup, platform), {
    platform,
    linksOnly: rest.includes('--links-only'),
    backup: rest.includes('--backup'),
    async authorize() {
      // The engine's output is piped, so sudo could not ask later: ask once on the real terminal.
      await renderer.suspend()
      process.stdout.write('\n  Package installs may need administrator access.\n')
      const granted = spawnSync('sudo', ['-v'], { stdio: 'inherit' }).status === 0
      await renderer.resume()
      if (granted) keepAlive ??= setInterval(() => spawn('sudo', ['-n', '-v'], { stdio: 'ignore' }), 60_000)
      return granted
    },
  }).catch((error) => {
    renderer.destroy()
    console.error(`  [FAIL] ${error.message}`)
    return 1
  })
  clearInterval(keepAlive)
  renderer.destroy()
  await renderer.closed
  process.exit(code)
}
