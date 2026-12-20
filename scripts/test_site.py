import unittest
from html.parser import HTMLParser
from pathlib import Path
from urllib.parse import unquote
import re
class Page(HTMLParser):
    def __init__(self):
        super().__init__(); self.ids=set(); self.duplicates=set(); self.assets=[]
    def handle_starttag(self,tag,attrs):
        a=dict(attrs)
        if 'id' in a:
            if a['id'] in self.ids: self.duplicates.add(a['id'])
            self.ids.add(a['id'])
        if tag in ('script','link','img'): self.assets.append(a)
class SiteTests(unittest.TestCase):
    def test_bundled_homepage(self):
        text=Path('index.html').read_text()
        page=Page();page.feed(text)
        self.assertFalse(page.duplicates)
        self.assertTrue({'setup-command'} <= page.ids)
        self.assertTrue({'site-styles','site-runtime','home','agent-url','lookup','project-id','projects','open-ai'} <= page.ids)
        self.assertIn('[hidden]{display:none!important}',text)
        self.assertNotIn('class="hero-cat"',text)
        self.assertNotIn('id="show-lookup"',text)
        self.assertNotIn('id="agent"',text)
        self.assertNotIn('id="run-command"',text)
        self.assertNotIn('Package submission pending',text)
        self.assertNotIn('winget install Geodex.Geodex',text)
        self.assertNotIn('Windows · WinGet',text)
        self.assertIn('scoop bucket add geodex https://github.com/fuckcatto/geodex.git\nscoop install geodex/geodex',text)
        self.assertIn('data-copy="setup-command"',text)
        self.assertIn('scoop update geodex',text)
        self.assertIn('geodex compiler setup',text)
        self.assertIn('real game loading is not yet verified',text)
        self.assertNotIn('Run reviewed installer?',text)
        self.assertNotIn('href="assets/site.css"',text)
        self.assertNotIn('src="assets/site.js"',text)
        self.assertIn('data:image/svg+xml,',text)
    def test_approved_cat_icon(self):
        icon = Path('assets/devcat-v3.svg').read_text(encoding='utf-8')
        self.assertEqual(icon, Path('assets/devcat.svg').read_text(encoding='utf-8'))
        self.assertIn('viewBox="0 0 128 128"', icon)
        self.assertIn('stroke-width="2.15"', icon)
        self.assertNotIn('<circle', icon)
        html = Path('index.html').read_text(encoding='utf-8')
        embeds = re.findall(r'data:image/svg\+xml,([^"]+)', html)
        small = Path('assets/devcat-small.svg').read_text(encoding='utf-8')
        self.assertIn('stroke-width="4.4"', small)
        self.assertNotIn('<circle', small)
        self.assertIn('M12 69 L3 84 L20 85 Z', small)
        self.assertIn('fill="#F5F5F5" stroke="none"', small)
        self.assertIn('M48 105 C22 111 9 99 11 83', small)
        self.assertEqual(sum(unquote(e) == small for e in embeds), 2)
    def test_canonical_domain(self):
        old = 'https://' + 'fuckcatto.github.io' + '/geodex/'
        domain = 'https://geodex.work/'
        paths = ('index.html', 'assets/site.js', 'README.md', 'AGENTS.md', 'agent.md',
                 'agents/chatgpt.md', 'agents/claude.md', 'agents/deepseek.md',
                 'ai/chatgpt/index.html', 'ai/claude/index.html', 'ai/deepseek/index.html',
                 'ai/reference/index.html', 'terminal/packaging/manifest.py')
        for path in paths:
            with self.subTest(path=path):
                text = Path(path).read_text(encoding='utf-8')
                self.assertNotIn(old, text)
                self.assertIn(domain, text)
        self.assertEqual(Path('CNAME').read_text().strip(), 'geodex.work')
    def test_ai_reference(self):
        text=Path('ai/reference/index.html').read_text()
        self.assertIn('Agent protocol',text)
        self.assertIn('Registry contract',text)
        self.assertNotIn('<script',text)
    def test_agent_pages(self):
        for path in ('ai/index.html','ai/claude/index.html','ai/chatgpt/index.html','ai/deepseek/index.html'):
            text=Path(path).read_text()
            self.assertIn('<article>',text)
            self.assertIn('assets/devcat-small.svg',text)
            self.assertNotIn('<script',text)
if __name__=='__main__':unittest.main()
