#!/usr/bin/env python3
"""Browser acceptance smoke; run after demo-check.py seeds the demo."""
from pathlib import Path
import re
from playwright.sync_api import sync_playwright, expect
from importlib.machinery import SourceFileLoader
checks=SourceFileLoader('demo_check','scripts/demo-check.py').load_module()
with sync_playwright() as p:
    browser=p.chromium.launch()
    ctx=browser.new_context(http_credentials={'username':checks.V['FV_DEMO_USER'],'password':checks.V['FV_DEMO_PASSWORD']},viewport={'width':1440,'height':900})
    page=ctx.new_page(); errors=[]; page.on('pageerror',lambda e:errors.append(str(e)))
    page.goto(checks.BASE,wait_until='domcontentloaded')
    expect(page.get_by_role('heading',name='System Resilience Dashboard')).to_be_visible(timeout=30000)
    expect(page.get_by_text('Local engine: ready')).to_be_visible(timeout=30000)
    nav=page.get_by_role('navigation',name='Main navigation')
    out=Path('lab/reports/demo/screenshots');out.mkdir(parents=True,exist_ok=True)
    page.screenshot(path=str(out/'dashboard.png'),full_page=True)
    for title in ('Projects','Architecture Builder','Scenarios','Simulations','Analytics','Compare','History & Reports','Intelligence Center','Experiment Lab','Observability Center'):
        nav.get_by_role('button',name=title,exact=True).click();expect(page.get_by_role('heading',name=title,exact=True).first).to_be_visible(timeout=15000)
        if title=='Intelligence Center':
            expect(page.get_by_text('Analyze a stored simulation',exact=True)).to_be_visible(timeout=15000)
            page.get_by_role('button',name=re.compile(r'Evaluate top \d+ hypotheses')).click(timeout=30000)
            expect(page.get_by_role('button',name='Export comparison JSON').first).to_be_visible(timeout=30000)
        if title=='Experiment Lab':expect(page.get_by_text('Verified experiment summary')).to_be_visible(timeout=15000)
        if title=='Observability Center':expect(page.get_by_text('Observability evidence',exact=True)).to_be_visible(timeout=15000)
        if title in ('Intelligence Center','Experiment Lab','Observability Center'):page.screenshot(path=str(out/(title.lower().replace(' ','-')+'.png')),full_page=True)
    page.set_viewport_size({'width':390,'height':844});nav.get_by_role('button',name='Dashboard',exact=True).click();expect(page.get_by_role('heading',name='System Resilience Dashboard')).to_be_visible()
    page.screenshot(path=str(out/'mobile.png'),full_page=True)
    assert not errors,errors
    ctx.close();browser.close()
print('PASS: desktop navigation, hosted lab evidence, mobile rendering, no page exceptions')
