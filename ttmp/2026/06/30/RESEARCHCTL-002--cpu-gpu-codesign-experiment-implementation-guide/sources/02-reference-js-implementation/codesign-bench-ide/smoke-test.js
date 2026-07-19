const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch();
  const page = await browser.newPage({ viewport: { width: 1400, height: 900 } });

  const consoleErrors = [];
  const pageErrors = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') consoleErrors.push(msg.text());
  });
  page.on('pageerror', (err) => pageErrors.push(err.message));

  await page.goto('http://localhost:8911/ide.html', { waitUntil: 'networkidle', timeout: 20000 });

  // give the auto-run + CDN libs time to settle
  await page.waitForTimeout(1500);

  const initialCardCount = await page.locator('.viz-pane .card').count();
  const hasCodeMirror = await page.evaluate(() => !!window.CodeMirror);
  const hasChart = await page.evaluate(() => !!window.Chart);
  const statusText = await page.locator('#status-pill').textContent();

  console.log('--- after initial auto-run ---');
  console.log('CodeMirror loaded:', hasCodeMirror);
  console.log('Chart.js loaded:', hasChart);
  console.log('status pill:', statusText);
  console.log('card count:', initialCardCount);
  console.log('console errors:', JSON.stringify(consoleErrors));
  console.log('page errors:', JSON.stringify(pageErrors));

  // screenshot of default state
  await page.screenshot({ path: '/home/claude/bench/screenshot-initial.png' });

  // switch through each script preset and run it
  const scriptPresets = ['cpuvsaccel', 'threedevice', 'transferbound', 'policycomparison', 'sweep', 'adhoc'];
  await page.click('#tabbtn-script');
  for (const key of scriptPresets) {
    await page.selectOption('#preset-select', key);
    await page.click('#run-btn');
    await page.waitForTimeout(400);
    const cards = await page.locator('.viz-pane .card').count();
    const status = await page.locator('#status-pill').textContent();
    console.log(`preset=${key} -> status=${status} cards=${cards}`);
  }

  // streams tab: should warn "no lastResult" only if nothing run yet -- but we just ran adhoc, so lastResult exists
  await page.click('#tabbtn-streams');
  for (const key of ['meanduration', 'taskcount', 'p95', 'decisions']) {
    await page.selectOption('#preset-select', key);
    await page.click('#run-btn');
    await page.waitForTimeout(300);
    const cards = await page.locator('.viz-pane .card').count();
    const status = await page.locator('#status-pill').textContent();
    console.log(`stream=${key} -> status=${status} cards=${cards}`);
  }

  // plugins tab sync check: selecting transferbound script should switch plugin preset to bandwidth
  await page.click('#tabbtn-script');
  await page.selectOption('#preset-select', 'transferbound');
  await page.click('#tabbtn-plugins');
  const pluginSelectValue = await page.locator('#preset-select').inputValue();
  console.log('plugin preset after selecting transferbound script:', pluginSelectValue);

  await page.screenshot({ path: '/home/claude/bench/screenshot-final.png', fullPage: false });

  console.log('--- FINAL console errors ---', JSON.stringify(consoleErrors));
  console.log('--- FINAL page errors ---', JSON.stringify(pageErrors));

  await browser.close();
})();
