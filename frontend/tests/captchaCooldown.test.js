import { describe, expect, test } from 'bun:test'
import { isCaptchaCooldownError } from '../src/lib/captchaCooldown.ts'

describe('captcha cooldown errors', () => {
  test('recognizes the server captcha lockout', () => {
    expect(
      isCaptchaCooldownError({
        response: { status: 429, data: { code: 'CAPTCHA_COOLDOWN_ACTIVE' } },
      }),
    ).toBe(true)
  })

  test('does not confuse pair cooldown or rate limiting with captcha lockout', () => {
    expect(
      isCaptchaCooldownError({ response: { status: 429, data: { code: 'RATE_LIMITED' } } }),
    ).toBe(false)
    expect(
      isCaptchaCooldownError({ response: { status: 429, data: { code: 'COOLDOWN_ACTIVE' } } }),
    ).toBe(false)
    expect(isCaptchaCooldownError({ response: { status: 403, data: { code: 'CAPTCHA_COOLDOWN_ACTIVE' } } })).toBe(false)
  })

  test('handles malformed and non-http errors safely', () => {
    expect(isCaptchaCooldownError(undefined)).toBe(false)
    expect(isCaptchaCooldownError(new Error('network failure'))).toBe(false)
    expect(isCaptchaCooldownError({ response: { status: 429 } })).toBe(false)
  })
})
