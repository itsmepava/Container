import React, { useState } from 'react';
import { Text, View } from 'react-native';
import { Banner, Body, Button, Card, Field, H2 } from '@/components/ui';
import { api, ApiError, Milestone } from '@/lib/api';
import { dayTime } from '@/lib/format';
import { useTheme } from '@/lib/theme';

/** Post-B/L import milestones for a won container, with the next step to record. */
export function MilestoneTimeline({ tenderId, steps, onChange }: { tenderId: number; steps: Milestone[]; onChange: (s: Milestone[]) => void }) {
  const t = useTheme();
  const [reference, setReference] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const done = steps.filter(s => s.done).length;
  const next = steps.find(s => s.next);

  async function record() {
    if (!next) return;
    setBusy(true);
    setError('');
    try {
      onChange(await api.recordMilestone(tenderId, { kind: next.kind, reference: reference.trim() || undefined }));
      setReference('');
    } catch (e) {
      setError((e as ApiError).message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card style={{ gap: 10 }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'baseline' }}>
        <H2>Shipment after B/L</H2>
        <Text style={{ color: t.muted, fontSize: 13 }}>{done} of {steps.length}</Text>
      </View>
      <View style={{ height: 6, borderRadius: 3, backgroundColor: t.line, overflow: 'hidden' }}>
        <View style={{ width: `${(done / Math.max(1, steps.length)) * 100}%`, height: 6, backgroundColor: t.brand }} />
      </View>
      {steps.map((s, i) => (
        <View key={s.kind} style={{ flexDirection: 'row', gap: 12 }}>
          <View style={{ alignItems: 'center' }}>
            <View style={{ width: 26, height: 26, borderRadius: 13, alignItems: 'center', justifyContent: 'center', borderWidth: 2,
              borderColor: s.done || s.next ? t.brand : t.line, backgroundColor: s.done ? t.brand : t.card }}>
              <Text style={{ fontSize: 12, fontWeight: '800', color: s.done ? (t.dark ? '#1B1A1A' : '#FFFFFF') : s.next ? t.accent : t.muted }}>{s.done ? '✓' : s.seq}</Text>
            </View>
            {i < steps.length - 1 ? <View style={{ width: 2, flex: 1, minHeight: 14, backgroundColor: s.done ? t.brand : t.line }} /> : null}
          </View>
          <View style={{ flex: 1, paddingBottom: 12 }}>
            <Text style={{ fontSize: 15, fontWeight: s.done || s.next ? '700' : '500', color: s.done || s.next ? t.ink : t.muted }}>{s.label}</Text>
            {s.done && s.at ? <Body small muted>{dayTime(s.at)}{s.reference ? ` · ${s.reference}` : ''}</Body> : null}
            {s.next ? <Body small muted>{s.help}</Body> : null}
          </View>
        </View>
      ))}
      {next ? (
        <View style={{ gap: 8, borderTopWidth: 1, borderTopColor: t.line, paddingTop: 12 }}>
          <Field label="Reference (optional)" value={reference} onChangeText={setReference} placeholder={next.kind === 'customs_boi_cleared' ? 'CUSDEC / BOI no.' : next.kind === 'vessel_departed' ? 'B/L no.' : 'Gate-in or receipt no.'} autoCapitalize="characters" maxLength={80} testID="milestone-ref" />
          {error ? <Banner tone="red" text={error} /> : null}
          <Button title={`Mark “${next.short}” done now`} onPress={record} loading={busy} testID="milestone-next" />
        </View>
      ) : (
        <Banner tone="green" text="All milestones recorded: cargo is ready for pickup." />
      )}
    </Card>
  );
}
