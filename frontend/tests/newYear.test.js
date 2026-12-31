import { expect, test } from 'bun:test'
import { hugCompletedToast, hugFeedPhrase, hugSuggestionPhrase, hugTypeLabel } from '../src/lib/utils'

test('New Year hugs have distinct labels in the inbox, feed and history', () => {
  expect(hugTypeLabel('new_year')).toBe('Новогодние')
  expect(hugSuggestionPhrase('new_year')).toContain('по-новогоднему')
  expect(hugFeedPhrase('female', 'new_year')).toBe('по-новогоднему обняла')
  expect(hugCompletedToast('Мира', 'new_year')).toContain('Новогодние')
  expect(hugFeedPhrase('male', 'standard')).toBe('обнял')
})
