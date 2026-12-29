// Exercise the real mini-program HTTP gateway against a disposable Mingzhang application.
import { execFileSync, spawn } from 'node:child_process'
import { randomBytes } from 'node:crypto'
import { once } from 'node:events'
import { mkdtempSync, rmSync } from 'node:fs'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { setTimeout as wait } from 'node:timers/promises'

export async function freePort() {
  const probe = createServer()
  probe.listen(0, '127.0.0.1')
  await once(probe, 'listening')
  const port = probe.address().port
  probe.close()
  await once(probe, 'close')
  return port
}

export async function withService(run) {
  const temp = mkdtempSync(join(tmpdir(), 'mingzhang-http-'))
  const binary = join(temp, 'mingzhang')
  let api
  try {
    execFileSync('go', ['build', '-o', binary, './cmd/mingzhang'], { cwd: '..', stdio: 'inherit' })
    const address = '127.0.0.1:' + await freePort()
    const origin = 'http://' + address
    api = spawn(binary, ['serve', '--migrate'], { cwd: temp, stdio: ['ignore','ignore','inherit'], env: {
      ENV:'development', DATABASE_DRIVER:'sqlite', DATABASE_SQLITE_PATH:join(temp,'ledger.db'),
      STORAGE_DRIVER:'local', STORAGE_LOCAL_PATH:join(temp,'objects'), LOG_LEVEL:'error',
      HTTP_ADDR:address, AUTH_DEV_LOGIN_ENABLED:'true', JOB_WORKER_ENABLED:'true', JOB_POLL_INTERVAL:'250ms', JWT_SIGNING_KEY:randomBytes(40).toString('hex'),
    } })
    for (let i=0; i<150; i++) {
      if (api.exitCode !== null) throw new Error('Isolated application failed to start')
      if (await fetch(origin+'/health/ready').then(r=>r.ok,()=>false)) return await run(origin, temp)
      await wait(100)
    }
    throw new Error('Mingzhang failed its readiness check')
  } finally {
    if (api && api.exitCode === null) { api.kill('SIGTERM'); await once(api,'exit') }
    rmSync(temp, { recursive:true, force:true })
  }
}
