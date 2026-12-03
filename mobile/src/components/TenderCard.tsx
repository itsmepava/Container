import { useRouter } from 'expo-router';
import React from 'react';
import { Pressable, Text, View } from 'react-native';
import { Pill, Row } from '@/components/ui';
import { ShipmentSummary, Tender } from '@/lib/api';
import { day, money, until } from '@/lib/format';
import { useTheme } from '@/lib/theme';

function Stat({ label, value }: { label: string; value: string }) {
  const t = useTheme();
  return (
    <View style={{ flex: 1 }}>
      <Text style={{ fontSize: 16, fontWeight: '800', color: t.ink }}>{value}</Text>
      <Text style={{ fontSize: 12, color: t.muted }}>{label}</Text>
    </View>
  );
}

/** Five-segment milestone bar with the latest and next step. */
export function ShipmentBar({ s }: { s: ShipmentSummary }) {
  const t = useTheme();
  const complete = s.done >= s.total;
  return (
    <View testID="shipment-bar" style={{ gap: 6 }}>
      <Row style={{ gap: 4 }}>
        {Array.from({ length: s.total }, (_, i) => (
          <View key={i} style={{ flex: 1, height: 5, borderRadius: 99, backgroundColor: i < s.done ? t.accent : t.line, opacity: i === s.done ? 0.5 : 1 }} />
        ))}
      </Row>
      {complete ? (
        <Text style={{ color: t.green, fontWeight: '600' }}>All milestones recorded · ready for pickup</Text>
      ) : (
        <Text style={{ color: t.ink }}>
          <Text style={{ color: t.muted }}>{s.latest} · </Text>
          <Text style={{ fontWeight: '700' }}>Next: {s.next}</Text>
          <Text style={{ color: t.muted }}> ({s.done}/{s.total})</Text>
        </Text>
      )}
    </View>
  );
}

export function TenderCard({ tender, href }: { tender: Tender; href?: string }) {
  const t = useTheme();
  const router = useRouter();
  const target = href ?? `/tender/${tender.id}`;
  let pill: React.ReactNode = null;
  if (tender.result === 'won') pill = <Pill label="Awarded" tone="green" />;
  else if (tender.result === 'lost') pill = <Pill label="Not won" />;
  else if (tender.open && !tender.myBid) pill = <Pill label="New" tone="blue" />;
  else if (tender.open) pill = <Pill label="Bid placed" tone="green" />;
  else if (tender.status === 'closed') pill = <Pill label="Bids closed" tone="amber" />;

  return (
      <Pressable accessibilityRole="button" accessibilityLabel={`${tender.lane}, ${tender.ref}`} onPress={() => router.push(target as any)} style={({ pressed }) => ({ backgroundColor: t.card, borderRadius: 14, borderWidth: 1, borderColor: t.line, padding: 16, gap: 12, opacity: pressed ? 0.85 : 1 })}>
        <Row style={{ justifyContent: 'space-between', alignItems: 'flex-start' }}>
          <View style={{ flex: 1 }}>
            <Text style={{ fontSize: 17, fontWeight: '700', color: t.ink }}>{tender.lane}</Text>
            <Text style={{ fontSize: 13, color: t.muted, marginTop: 2 }}>
              {tender.ref} · Week {tender.week}{tender.vessel ? ` · ETD ${day(tender.vessel.etd)}` : ''}
            </Text>
          </View>
          {pill}
        </Row>
        <Row>
          <Stat label="container" value={`1 × ${tender.boxCode}`} />
          <Stat label="volume" value={`${tender.cbm.toFixed(1)} CBM`} />
          <Stat label="weight" value={`${tender.tonnes.toFixed(1)} t`} />
        </Row>
        {tender.result === 'won' && tender.shipment ? (
          <ShipmentBar s={tender.shipment} />
        ) : tender.result === 'won' ? (
          <Text style={{ color: t.green, fontWeight: '600' }}>You won at USD {money(tender.wonAmount ?? 0)} · see shippers and upload your booking confirmation</Text>
        ) : tender.open ? (
          <Text style={{ color: t.amber, fontWeight: '600' }}>
            Closes in {until(tender.closesAt)}{tender.myBid ? ` · your bid USD ${money(tender.myBid.amount)}` : ''}
          </Text>
        ) : tender.myBid ? (
          <Text style={{ color: t.muted }}>Your bid USD {money(tender.myBid.amount)}</Text>
        ) : null}
      </Pressable>
  );
}
