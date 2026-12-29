import fs from 'node:fs'
import path from 'node:path'
import { execFileSync } from 'node:child_process'
import less from 'less'

// Compile the sources into a self-contained project for simulators without TS/Less plug-ins.
export async function buildWeapp(output) {
  const root = path.resolve('miniprogram')
  const config = JSON.parse(fs.readFileSync('project.config.json', 'utf8'))
  if (!fs.existsSync(path.join(root, 'miniprogram_npm/mobx-miniprogram/index.js'))) {
    throw new Error('请先在微信开发者工具中对 mp 执行「构建 npm」')
  }
  fs.cpSync(root, output, {
    recursive: true,
    filter: file => !/\.(ts|less|map)$/.test(file) && file !== path.join(root, 'mock'),
  })
  const tsc = process.platform === 'win32' ? 'tsc.cmd' : 'tsc'
  execFileSync(path.resolve('node_modules/.bin', tsc), [
    '--rootDir', root, '--outDir', output, '--sourceMap', 'false', '--noEmitOnError',
  ], { stdio: 'inherit' })
  for (const file of fs.globSync('**/*.less', { cwd: root })) {
    const filename = path.join(root, file)
    const { css } = await less.render(fs.readFileSync(filename, 'utf8'), { filename })
    fs.writeFileSync(path.join(output, file.replace(/less$/, 'wxss')), css)
  }
  // The development-only mock is TypeScript and tsc emits it even though it isn't imported by the runtime.
  fs.rmSync(path.join(output, 'mock'), { recursive: true, force: true })
  config.miniprogramRoot = config.srcMiniprogramRoot = './'
  config.setting.useCompilerPlugins = []
  config.setting.ignoreUploadUnusedFiles = false
  config.setting.packNpmManually = false
  delete config.setting.packNpmRelationList
  fs.writeFileSync(path.join(output, 'project.config.json'), JSON.stringify(config, null, 2))
}

if (import.meta.main) {
  const output = path.resolve('dist/weapp')
  fs.rmSync(output, { recursive: true, force: true })
  await buildWeapp(output)
  console.log('微信开发者工具可直接导入', output)
}
