export interface CaptchaCooldownError {
  response?: {
    status?: number
    data?: {
      code?: string
    }
  }
}

/** Returns true only for the server-enforced captcha lockout. */
export function isCaptchaCooldownError(error: unknown): error is CaptchaCooldownError {
  const response = (error as CaptchaCooldownError | undefined)?.response
  return response?.status === 429 && response.data?.code === 'CAPTCHA_COOLDOWN_ACTIVE'
}
