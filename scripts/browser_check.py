from pathlib import Path
from playwright.sync_api import sync_playwright

url = Path('index.html').resolve().as_uri()
with sync_playwright() as p:
    browser = p.chromium.launch()
    for width, height in [(1440,900),(390,844)]:
        page = browser.new_page(viewport={'width':width,'height':height})
        errors=[]
        page.on('pageerror', lambda err: errors.append(str(err)))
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
        assert page.locator('#agent-url').get_attribute('href').endswith('/ai/claude/')
        assert page.locator('#open-ai').is_visible()
        page.locator('[data-tab="projects"]').click()
        assert not page.locator('#home').is_visible()
        assert page.locator('#lookup').is_visible()
        page.locator('#project-id').fill('bad')
        page.locator('#lookup-form button').click()
        assert '16–20' in page.locator('#lookup-result').inner_text()
        page.locator('[data-tab="terminal"]').click()
        assert page.locator('#terminal').is_visible()
        assert page.locator('#terminal .terminal-line').count() == 2
        page.locator('[data-tab="agent"]').click()
        assert page.locator('#agent').is_visible()
        page.locator('#agent [data-ai="chatgpt"]').click()
        assert page.locator('#agent-url-2').get_attribute('href').endswith('/ai/chatgpt/')
        assert page.locator('#agent #open-ai-2').is_visible()
        page.locator('[data-tab="docs"]').click()
        assert page.locator('#docs').is_visible()
        assert page.locator('#docs .human-commands > div').count() == 7
        assert not page.locator('#docs .human-commands').is_visible()
        page.locator('#docs details summary').first.click()
        assert page.locator('#docs .human-commands').is_visible()
        assert page.locator('#docs a[href*="knowledge/"]').count() == 0
        assert not page.locator('#home').is_visible()
        page.locator('[data-tab="home"]').click()
        page.locator('#home [data-ai="universal"]').click()
        assert not page.locator('#open-ai').is_visible()
        assert page.locator('html').evaluate('(e)=>e.scrollWidth <= innerWidth')
        assert not errors, errors
        page.screenshot(path=f'geodex-{width}.png',full_page=True)
        page.close()
    browser.close()
print('Desktop and mobile browser checks passed')
