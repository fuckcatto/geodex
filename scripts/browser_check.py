from pathlib import Path
from playwright.sync_api import sync_playwright

url = Path('index.html').resolve().as_uri()
with sync_playwright() as p:
    browser = p.chromium.launch()
    for width, height in [(1440,900),(390,844)]:
        page = browser.new_page(viewport={'width':width,'height':height})
        errors=[]
        page.on('pageerror', lambda err: errors.append(str(err)))
        page.add_init_script("""Object.defineProperty(navigator, 'clipboard', {configurable:true, value:{writeText: async (text) => {window.copiedText = text;}}});""")
        page.goto(url)
        assert page.locator('body').evaluate('(e)=>getComputedStyle(e).display') == 'flex'
        assert page.locator('.top').evaluate('(e)=>getComputedStyle(e).display') == 'grid'
        assert not page.locator('#lookup').is_visible()
        assert page.locator('#home h1').inner_text() == 'geodex.'
        assert page.locator('#home .hero img').count() == 0
        assert page.locator('#home .home-features a').count() == 3
        assert page.locator('#home .handoff').count() == 1
        assert not page.locator('#open-ai').is_visible()
        page.locator('#home [data-ai="claude"]').click()
        assert page.locator('#agent-url').get_attribute('href') == 'https://geodex.work/ai/claude/'
        assert page.locator('#open-ai').is_visible()
        page.locator('[data-tab="projects"]').click()
        assert not page.locator('#home').is_visible()
        assert page.locator('#lookup').is_visible()
        page.locator('#project-id').fill('bad')
        page.locator('#lookup-form button').click()
        assert '16–20' in page.locator('#lookup-result').inner_text()
        page.locator('[data-tab="terminal"]').click()
        assert page.locator('#terminal').is_visible()
        assert page.locator('#terminal .terminal-line').count() == 1
        setup = 'scoop bucket add geodex https://github.com/fuckcatto/geodex.git\nscoop install geodex/geodex'
        assert page.locator('#terminal #setup-command').text_content() == setup
        assert page.locator('#terminal .package-pending, #terminal .terminal-bottom').count() == 0
        page.locator('#terminal [data-copy="setup-command"]').click()
        assert page.evaluate('window.copiedText') == setup
        assert page.locator('html').evaluate('(e)=>e.scrollWidth <= innerWidth')
        assert page.locator('[data-tab="agent"]').count() == 0
        page.locator('[data-tab="docs"]').click()
        assert page.locator('#docs').is_visible()
        assert page.locator('#docs .human-commands > div').count() == 18
        assert not page.locator('#docs .human-commands').is_visible()
        page.wait_for_timeout(400)
        accordion=page.locator('#docs details').first
        measurement=accordion.evaluate("""async e => {
            const height=()=>e.getBoundingClientRect().height;
            const start=height();
            e.querySelector('summary').click();
            await new Promise(r=>setTimeout(r,80));
            const middle=height();
            await new Promise(r=>setTimeout(r,400));
            const end=height();
            e.querySelector('summary').click();
            await new Promise(r=>setTimeout(r,80));
            const closing=height();
            await new Promise(r=>setTimeout(r,400));
            return {start,middle,end,closing,closed:height(),open:e.open};
        }""")
        assert measurement['start'] < measurement['middle'] < measurement['end'], measurement
        assert measurement['start'] < measurement['closing'] < measurement['end'], measurement
        assert abs(measurement['closed']-measurement['start']) < 2 and not measurement['open'], measurement
        page.locator('#docs details summary').first.click()
        page.wait_for_timeout(400)
        assert page.locator('#docs .human-commands').is_visible()
        page.emulate_media(reduced_motion='reduce')
        page.locator('#docs details summary').first.click()
        assert not page.locator('#docs .human-commands').is_visible()
        page.emulate_media(reduced_motion='no-preference')
        assert page.locator('#docs a[href*="knowledge/"]').count() == 0
        assert not page.locator('#home').is_visible()
        page.locator('[data-tab="home"]').click()
        page.locator('#home [data-ai="universal"]').click()
        assert not page.locator('#open-ai').is_visible()
        assert page.locator('#agent-url').get_attribute('href') == 'https://geodex.work/ai/'
        assert page.locator('html').evaluate('(e)=>e.scrollWidth <= innerWidth')
        assert not errors, errors
        page.wait_for_timeout(400)
        page.screenshot(path=f'geodex-{width}.png',full_page=True)
        page.close()
    browser.close()
print('Desktop and mobile browser checks passed')
