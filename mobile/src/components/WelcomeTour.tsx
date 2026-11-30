import Ionicons from '@expo/vector-icons/Ionicons';
import React, { useEffect, useState } from 'react';
import { Modal, Pressable, Text, View } from 'react-native';
import { getItem, setItem } from '@/lib/storage';
import { useTheme } from '@/lib/theme';

const KEY = 'eimsky.tour.v1';

type Slide = { icon: keyof typeof Ionicons.glyphMap; title: string; body: string };

export const slides: Slide[] = [
  { icon: 'boat-outline', title: 'Welcome to Eimsky', body: 'Eimsky fills full containers with many factories’ cargo. You bid to carry the whole box, Shanghai, Ningbo or Chennai to Colombo, and get paid for the full FCL.' },
  { icon: 'notifications-outline', title: 'New tenders come to you', body: 'When a container on one of your lanes is ready, you get a notification. Tenders shows each box: size, cargo mix, vessel and the bid deadline.' },
  { icon: 'pricetags-outline', title: 'One sealed bid', body: 'Enter your all-in price and confirm it covers ocean freight, origin and destination charges and de-stuffing, on the requested vessel. Nobody sees other bids. You can change yours until bidding closes.' },
  { icon: 'trophy-outline', title: 'If you win', body: 'Awarded shows the shippers’ contacts and documents through secure links. Upload your booking confirmation, and the B/L copy within 24 hours.' },
  { icon: 'help-circle-outline', title: 'Need this again?', body: 'Open Profile and tap “Show the welcome tour”.' },
];

/** Shows the welcome tour once per device, or again when `open` is set. */
export function WelcomeTour({ open, onClose }: { open?: boolean; onClose?: () => void }) {
  const t = useTheme();
  const [visible, setVisible] = useState(false);
  const [i, setI] = useState(0);

  useEffect(() => {
    if (open) {
      setI(0);
      setVisible(true);
      return;
    }
    getItem(KEY).then(v => {
      if (!v) setVisible(true);
    });
  }, [open]);

  const done = () => {
    setVisible(false);
    setItem(KEY, '1');
    onClose?.();
  };
  const s = slides[i];
  const last = i === slides.length - 1;

  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={done}>
      <View style={{ flex: 1, backgroundColor: 'rgba(0,0,0,0.5)', justifyContent: 'center', padding: 20 }}>
        <View testID="welcome-tour" accessibilityViewIsModal style={{ backgroundColor: t.card, borderRadius: 16, padding: 22, borderWidth: 1, borderColor: t.line }}>
          <View style={{ width: 52, height: 52, borderRadius: 14, backgroundColor: t.primarySoft, alignItems: 'center', justifyContent: 'center', marginBottom: 14 }}>
            <Ionicons name={s.icon} size={28} color={t.brand} />
          </View>
          <Text style={{ color: t.muted, fontSize: 12, fontWeight: '700', letterSpacing: 0.5, textTransform: 'uppercase' }}>{i + 1} of {slides.length}</Text>
          <Text style={{ color: t.ink, fontSize: 21, fontWeight: '800', marginTop: 4, marginBottom: 8 }}>{s.title}</Text>
          <Text style={{ color: t.ink2, fontSize: 15, lineHeight: 22 }}>{s.body}</Text>
          <View style={{ flexDirection: 'row', gap: 5, marginTop: 18, marginBottom: 16 }}>
            {slides.map((_, j) => (
              <View key={j} style={{ width: j === i ? 18 : 7, height: 7, borderRadius: 4, backgroundColor: j === i ? t.primary : t.line }} />
            ))}
          </View>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center' }}>
            <Pressable testID="tour-skip" onPress={done} accessibilityRole="button" style={{ paddingVertical: 10, paddingRight: 10 }}>
              <Text style={{ color: t.muted, fontWeight: '600', fontSize: 15 }}>{last ? 'Close' : 'Skip'}</Text>
            </Pressable>
            <View style={{ flexDirection: 'row', gap: 8 }}>
              {i > 0 ? (
                <Pressable onPress={() => setI(i - 1)} accessibilityRole="button" style={{ paddingVertical: 10, paddingHorizontal: 16, borderRadius: 10, borderWidth: 1, borderColor: t.line }}>
                  <Text style={{ color: t.ink, fontWeight: '700', fontSize: 15 }}>Back</Text>
                </Pressable>
              ) : null}
              <Pressable testID="tour-next" onPress={() => (last ? done() : setI(i + 1))} accessibilityRole="button" style={{ paddingVertical: 10, paddingHorizontal: 18, borderRadius: 10, backgroundColor: t.primary }}>
                <Text style={{ color: t.onPrimary, fontWeight: '700', fontSize: 15 }}>{last ? 'Get started' : 'Next'}</Text>
              </Pressable>
            </View>
          </View>
        </View>
      </View>
    </Modal>
  );
}
