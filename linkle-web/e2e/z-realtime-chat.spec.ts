import { expect, test, type Browser, type Page } from '@playwright/test'

const uniqueMessage = (scope: string) => `${scope}-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`

// Seed split workspace mode so queue and realtime chat are visible together.
const roomPlaceholder = /Send a message|发送消息/
const publicPlaceholder = /Message public channel|发送到公频/
const publicTab = /^(Public|公频)$/
const sendButton = /^(Send|发送)$/

async function newChatPage(browser: Browser): Promise<Page> {
  const context = await browser.newContext()
  await context.addInitScript(() => {
    localStorage.setItem('mp_desktop_workspace_mode', 'split')
  })
  return context.newPage()
}

async function enterAsGuest(page: Page, name: string): Promise<void> {
  await page.goto('/')
  await page.getByRole('button', { name: /Continue as guest|以访客身份进入/ }).click()
  await page.getByLabel(/Nickname|昵称/).fill(name)
  await page.getByRole('button', { name: /Join now|立即进入/ }).click()
  await page.getByRole('button', { name: /Enter Lounge|进入 Lounge/ }).click()
  await expect(page.getByPlaceholder(roomPlaceholder)).toBeVisible({ timeout: 15_000 })
}

test('room and public chat remain isolated while synchronizing between clients', async ({ browser }) => {
  const sender = await newChatPage(browser)
  const receiver = await newChatPage(browser)

  try {
    await enterAsGuest(sender, 'Realtime Sender')
    await enterAsGuest(receiver, 'Realtime Receiver')

    const roomMessage = uniqueMessage('room-chat')
    await sender.getByPlaceholder(roomPlaceholder).fill(roomMessage)
    await sender.getByRole('button', { name: sendButton }).click()
    await expect(receiver.getByText(roomMessage, { exact: true })).toBeVisible()

    await receiver.getByRole('tab', { name: publicTab }).click()
    await expect(receiver.getByText(roomMessage, { exact: true })).toBeHidden()

    await sender.getByRole('tab', { name: publicTab }).click()
    const publicMessage = uniqueMessage('public-chat')
    await sender.getByPlaceholder(publicPlaceholder).fill(publicMessage)
    await sender.getByRole('button', { name: sendButton }).click()
    await expect(receiver.getByText(publicMessage, { exact: true })).toBeVisible()
    await expect(receiver.getByText(roomMessage, { exact: true })).toBeHidden()
  } finally {
    await sender.context().close().catch(() => undefined)
    await receiver.context().close().catch(() => undefined)
  }
})
