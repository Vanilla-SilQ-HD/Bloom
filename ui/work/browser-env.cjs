const { spawn } = require('node:child_process');
const { chromium } = require('playwright-core');

const windows = process.platform === 'win32';

exports.relay = (arch, lang) => {
  const sh = ['bash', 'multi.sh', arch, lang];
  const command = windows ? ['wsl.exe', '-d', 'Ubuntu', '--exec', ...sh] : sh;
  return spawn(command[0], command.slice(1), { windowsHide: true, stdio: ['pipe', 'pipe', 'inherit'] });
};

exports.launch = () => chromium.launch({
  executablePath: process.env.BLOOM_TEST_BROWSER || (windows
    ? 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe'
    : '/usr/bin/google-chrome'),
  headless: true,
  chromiumSandbox: true,
  args: ['--disable-background-networking', '--no-first-run']
});
