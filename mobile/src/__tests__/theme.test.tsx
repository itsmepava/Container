import { act, fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { Text } from 'react-native';
import { ThemeProvider, useTheme } from '@/lib/theme';
import { ThemePicker } from '@/components/ThemeControls';

const store: Record<string, string> = {};
jest.mock('@/lib/storage', () => ({
  getItem: async (k: string) => store[k] ?? null,
  setItem: async (k: string, v: string) => { store[k] = v; },
}));
jest.mock('@expo/vector-icons/Ionicons', () => { const { Text } = require('react-native'); const I = (p: any) => <Text>{p.name}</Text>; return I; });

function Mode() {
  const t = useTheme();
  return <Text testID="mode">{t.dark ? 'dark' : 'light'}</Text>;
}

describe('theme preference', () => {
  it('switches to dark and remembers it', async () => {
    await render(<ThemeProvider><ThemePicker /><Mode /></ThemeProvider>);
    await act(async () => { fireEvent.press(screen.getByTestId('theme-dark')); });
    expect(screen.getByTestId('mode').props.children).toBe('dark');
    expect(store['eimsky.theme']).toBe('dark');
    await act(async () => { fireEvent.press(screen.getByTestId('theme-light')); });
    expect(screen.getByTestId('mode').props.children).toBe('light');
  });
});
