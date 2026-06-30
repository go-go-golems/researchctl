const { chromium } = require('playwright');

(async () => {
  const browser = await chromium.launch();
  const page = await browser.newPage({ viewport: { width: 1440, height: 920 } });

  const consoleErrors = [];
  const pageErrors = [];
  page.on('console', (msg) => { if (msg.type() === 'error') consoleErrors.push(msg.text()); });
  page.on('pageerror', (err) => pageErrors.push(err.message));

  await page.goto('http://localhost:8916/ide2.html', { waitUntil: 'networkidle', timeout: 20000 });
  await page.waitForTimeout(1200);

  const hasCodeMirror = await page.evaluate(() => !!window.CodeMirror);
  const hasChart = await page.evaluate(() => !!window.Chart);
  console.log('CodeMirror loaded:', hasCodeMirror, '| Chart.js loaded:', hasChart);
  console.log('initial status:', await page.locator('#status-pill').textContent());

  await page.screenshot({ path: '/home/claude/bench2/screenshot-graph.png' });

  const vizTabs = ['validate', 'checkdone', 'status', 'apply', 'render', 'graph'];
  for (const tab of vizTabs) {
    await page.click('#vtabbtn-' + tab);
    await page.waitForTimeout(300);
    const cardCount = await page.locator('#vscreen-' + tab + ' .card').count();
    const emptyCount = await page.locator('#vscreen-' + tab + ' .empty-state').count();
    console.log(`[fullchain] tab=${tab} cards=${cardCount} empty=${emptyCount}`);
  }
  await page.screenshot({ path: '/home/claude/bench2/screenshot-checkdone-fullchain.png' });

  // switch to broken preset
  await page.click('#tabbtn-project');
  await page.selectOption('#preset-select', 'broken');
  await page.click('#run-btn');
  await page.waitForTimeout(500);
  for (const tab of vizTabs) {
    await page.click('#vtabbtn-' + tab);
    await page.waitForTimeout(250);
    const cardCount = await page.locator('#vscreen-' + tab + ' .card').count();
    const emptyCount = await page.locator('#vscreen-' + tab + ' .empty-state').count();
    console.log(`[broken] tab=${tab} cards=${cardCount} empty=${emptyCount}`);
  }
  await page.click('#vtabbtn-validate');
  await page.waitForTimeout(200);
  const issueRows = await page.locator('#vscreen-validate .data-table tbody tr').count();
  console.log('[broken] validate issue rows:', issueRows);
  await page.screenshot({ path: '/home/claude/bench2/screenshot-validate-broken.png' });

  // check-done before
  await page.click('#tabbtn-project');
  await page.selectOption('#preset-select', 'checkdoneBefore');
  await page.click('#run-btn');
  await page.waitForTimeout(500);
  await page.click('#vtabbtn-checkdone');
  await page.waitForTimeout(300);
  const badgeBefore = await page.locator('#vscreen-checkdone .gate-badge').textContent();
  console.log('[checkdone-before] badge:', badgeBefore);
  await page.screenshot({ path: '/home/claude/bench2/screenshot-checkdone-before.png' });

  // check-done after
  await page.click('#tabbtn-project');
  await page.selectOption('#preset-select', 'checkdoneAfter');
  await page.click('#run-btn');
  await page.waitForTimeout(500);
  await page.click('#vtabbtn-checkdone');
  await page.waitForTimeout(300);
  const badgeAfter = await page.locator('#vscreen-checkdone .gate-badge').textContent();
  console.log('[checkdone-after] badge:', badgeAfter);
  await page.screenshot({ path: '/home/claude/bench2/screenshot-checkdone-after.png' });

  // back to fullchain, check render + status + apply screenshots
  await page.click('#tabbtn-project');
  await page.selectOption('#preset-select', 'fullchain');
  await page.click('#run-btn');
  await page.waitForTimeout(500);

  await page.click('#vtabbtn-status');
  await page.waitForTimeout(400);
  await page.screenshot({ path: '/home/claude/bench2/screenshot-status.png' });

  await page.click('#vtabbtn-apply');
  await page.waitForTimeout(300);
  await page.screenshot({ path: '/home/claude/bench2/screenshot-apply.png' });

  await page.click('#vtabbtn-render');
  await page.waitForTimeout(300);
  await page.screenshot({ path: '/home/claude/bench2/screenshot-render.png' });

  await page.click('#vtabbtn-graph');
  await page.waitForTimeout(400);
  await page.screenshot({ path: '/home/claude/bench2/screenshot-graph-fullchain.png' });

  // grammar + engine reference tabs render
  await page.click('#tabbtn-grammar');
  await page.waitForTimeout(200);
  await page.click('#tabbtn-engine');
  await page.waitForTimeout(200);

  console.log('--- console errors ---', JSON.stringify(consoleErrors));
  console.log('--- page errors ---', JSON.stringify(pageErrors));

  await browser.close();
})();
