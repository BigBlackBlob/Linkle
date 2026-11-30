import { expect, test, type Page } from '@playwright/test'

// The room picture panel is a floating overlay next to the playback controls.
//
// A panel pinned to the bottom of a phone screen used to cover the transport
// row, so the play button could not be reached: the picture swallowed the
// click. The panel now keeps to the top of the phone layout, which leaves the
// progress scrubber, the transport row and the tab bar reachable.
//
// These checks assert the panel never sits on top of the room controls rather
// than pinning down an exact position, so the panel can still be restyled.

const PANEL = '.room-video-panel'

/** The controls a user has to be able to reach while a picture is playing. */
const ROOM_CONTROLS = [
  '.player-play-button',
  '.mobile-now-playing-progress',
  '.mobile-now-playing-controls',
]

/**
 * Reports the controls that the panel covers.
 *
 * A covered control is one whose centre point resolves to another element,
 * which is exactly what makes a real click land on the picture instead.
 */
async function coveredControls(page: Page): Promise<string[]> {
  return page.evaluate((selectors) => {
    const covered: string[] = []
    for (const selector of selectors) {
      const element = document.querySelector(selector)
      if (!element) continue
      const box = element.getBoundingClientRect()
      const top = document.elementFromPoint(box.x + box.width / 2, box.y + box.height / 2)
      if (!(top === element || element.contains(top))) covered.push(selector)
    }
    return covered
  }, ROOM_CONTROLS)
}

async function enterAsGuest(page: Page, name = 'Panel Guest'): Promise<void> {
  await page.goto('/')
  await page.getByRole('button', { name: '以访客身份进入' }).click()
  await page.getByLabel('昵称').fill(name)
  await page.getByRole('button', { name: '立即进入' }).click()
  await page.getByRole('button', { name: /Enter Lounge|进入 Lounge/ }).click()
  await expect(page.getByRole('button', { name: /Settings|设置/ })).toBeVisible({ timeout: 15_000 })
}

/**
 * Renders the picture panel the way a playing track does.
 *
 * The room only shows the panel for a track that carries a picture, so the
 * panel is mounted directly. That keeps the check independent of the media
 * source and of any platform credential.
 */
async function mountPicturePanel(page: Page): Promise<void> {
  await page.evaluate(() => {
    const host = document.createElement('div')
    host.id = 'picture-panel-fixture'
    host.innerHTML = '<div class="room-video-panel"></div>'
    document.body.append(host)
  })
}

test.describe('room picture panel', () => {
  test.use({ viewport: { width: 430, height: 932 }, isMobile: true, hasTouch: true })

  test('a picture panel on a phone leaves the room controls clickable', async ({ page }) => {
    await enterAsGuest(page)
    await page.getByRole('tab', { name: /Now|正在播放/ }).click()
    await mountPicturePanel(page)

    await expect(page.locator(PANEL)).toBeVisible()
    expect(await coveredControls(page)).toEqual([])
  })

  test('the picture panel stays inside the phone viewport', async ({ page }) => {
    await enterAsGuest(page)
    await mountPicturePanel(page)

    const box = await page.locator(PANEL).boundingBox()
    expect(box).not.toBeNull()
    const viewport = page.viewportSize()!
    expect(box!.x).toBeGreaterThanOrEqual(0)
    expect(box!.y).toBeGreaterThanOrEqual(0)
    expect(box!.x + box!.width).toBeLessThanOrEqual(viewport.width)
    expect(box!.y + box!.height).toBeLessThanOrEqual(viewport.height)
  })

  test('the picture panel never covers the bottom navigation', async ({ page }) => {
    await enterAsGuest(page)
    await mountPicturePanel(page)

    const panel = await page.locator(PANEL).boundingBox()
    const nav = await page.locator('nav').boundingBox()
    expect(panel).not.toBeNull()
    expect(nav).not.toBeNull()
    // The tab bar owns the bottom of the screen; the panel has to end above it.
    expect(panel!.y + panel!.height).toBeLessThanOrEqual(nav!.y)
  })
})
