import { render, screen } from '@testing-library/react-native';
import React from 'react';
import { ShipmentBar } from '@/components/TenderCard';

jest.mock('@/lib/storage', () => ({ getItem: async () => null, setItem: async () => {} }));
jest.mock('expo-router', () => ({ useRouter: () => ({ push: jest.fn() }) }));

describe('ShipmentBar', () => {
  it('shows the latest and next milestone', async () => {
    await render(<ShipmentBar s={{ done: 2, total: 5, latest: 'Departed (ATD)', next: 'Arrived Colombo (ATA)', at: null }} />);
    expect(screen.getByText(/Next: Arrived Colombo/)).toBeTruthy();
    expect(screen.getByText(/2\/5/)).toBeTruthy();
  });
  it('shows completion', async () => {
    await render(<ShipmentBar s={{ done: 5, total: 5, latest: 'Ready for pickup', next: '', at: null }} />);
    expect(screen.getByText(/ready for pickup/)).toBeTruthy();
  });
});
