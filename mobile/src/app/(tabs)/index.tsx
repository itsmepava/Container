import React from 'react';
import { Text, View } from 'react-native';
import { Body } from '@/components/ui';
import { TenderList } from '@/components/TenderList';
import { Tender } from '@/lib/api';
import { useAuth } from '@/lib/auth';
import { until } from '@/lib/format';
import { useTheme } from '@/lib/theme';

function Summary({ items }: { items: Tender[] }) {
  const t = useTheme();
  if (!items.length) return null;
  const toBid = items.filter(x => !x.myBid).length;
  const next = items.reduce<Tender | null>((a, x) => (!a || x.closesAt < a.closesAt ? x : a), null);
  const stat = (n: string | number, label: string, color = t.ink) => (
    <View style={{ flex: 1 }}>
      <Text style={{ fontSize: 22, fontWeight: '800', color }}>{n}</Text>
      <Text style={{ fontSize: 12, color: t.muted }}>{label}</Text>
    </View>
  );
  return (
    <View style={{ flexDirection: 'row', backgroundColor: t.card, borderWidth: 1, borderColor: t.line, borderRadius: 14, padding: 14, gap: 8 }} testID="tender-summary">
      {stat(items.length, items.length === 1 ? 'open tender' : 'open tenders')}
      {stat(toBid, 'waiting for your bid', toBid ? t.accent : t.ink)}
      {next ? stat(until(next.closesAt), 'until the next closes', t.amber) : null}
    </View>
  );
}

export default function OpenTenders() {
  const { me } = useAuth();
  return (
    <TenderList
      scope="open"
      header={items => (
        <>
          <Summary items={items} />
          <Body muted small>Your lanes · shipper names are shared only with the winning forwarder after award.</Body>
        </>
      )}
      empty={{ title: 'No open tenders right now', body: `We'll send a push notification the moment a container on your lanes opens for bidding${me?.company?.laneIds?.length ? '' : '. Choose your lanes in Profile'}.` }}
    />
  );
}
