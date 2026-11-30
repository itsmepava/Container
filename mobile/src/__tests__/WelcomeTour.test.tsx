import { act, fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { WelcomeTour, slides } from '@/components/WelcomeTour';

jest.mock('@expo/vector-icons/Ionicons', () => { const { Text } = require('react-native'); const I = (p: any) => <Text>{p.name}</Text>; I.glyphMap = {}; return I; });

const store: Record<string, string> = {};
jest.mock('@/lib/storage', () => ({
  getItem: async (k: string) => store[k] ?? null,
  setItem: async (k: string, v: string) => { store[k] = v; },
}));

describe('WelcomeTour', () => {
  it('shows once, steps through, and remembers it was seen', async () => {
    const onClose = jest.fn();
    await render(<WelcomeTour onClose={onClose} />);
    expect(await screen.findByText('Welcome to Eimsky')).toBeTruthy();
    for (let i = 1; i < slides.length; i++) {
      await act(async () => { fireEvent.press(screen.getByTestId('tour-next')); });
    }
    expect(screen.getByText('Get started')).toBeTruthy();
    await act(async () => { fireEvent.press(screen.getByTestId('tour-next')); });
    expect(onClose).toHaveBeenCalled();
    expect(store['eimsky.tour.v1']).toBe('1');
  });
});
