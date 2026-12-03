import { act, fireEvent, render, screen } from '@testing-library/react-native';
import React from 'react';
import { MilestoneTimeline } from '@/components/MilestoneTimeline';
import { api, Milestone } from '@/lib/api';

jest.mock('@/lib/storage', () => ({ getItem: async () => null, setItem: async () => {} }));

const steps = (done: number): Milestone[] =>
  ['cargo_received_cfs', 'vessel_departed', 'arrived_colombo', 'customs_boi_cleared', 'destuffed_ready'].map((kind, i) => ({
    kind, seq: i + 1, label: `Step ${i + 1}`, short: `S${i + 1}`, help: `Help ${i + 1}`, done: i < done, next: i === done,
    at: i < done ? '2026-12-01T10:00:00Z' : undefined,
  }));

describe('MilestoneTimeline', () => {
  it('records the next step with a reference', async () => {
    const spy = jest.spyOn(api, 'recordMilestone').mockResolvedValue(steps(2));
    const onChange = jest.fn();
    await render(<MilestoneTimeline tenderId={7} steps={steps(1)} onChange={onChange} />);
    expect(screen.getByText('1 of 5')).toBeTruthy();
    await act(async () => { fireEvent.changeText(screen.getByTestId('milestone-ref'), ' bl-123 '); });
    await act(async () => { fireEvent.press(screen.getByTestId('milestone-next')); });
    expect(spy).toHaveBeenCalledWith(7, { kind: 'vessel_departed', reference: 'bl-123' });
    expect(onChange).toHaveBeenCalledWith(steps(2));
  });
  it('shows completion when every step is done', async () => {
    await render(<MilestoneTimeline tenderId={7} steps={steps(5)} onChange={() => {}} />);
    expect(screen.getByText(/ready for pickup/)).toBeTruthy();
    expect(screen.queryByTestId('milestone-next')).toBeNull();
  });
});
