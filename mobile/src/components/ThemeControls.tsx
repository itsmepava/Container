import Ionicons from '@expo/vector-icons/Ionicons';
import React from 'react';
import { Pressable, Text, View } from 'react-native';
import { ThemePref, useTheme, useThemePref } from '@/lib/theme';

/** Header button: switches between light and dark (like the web app's sun/moon). */
export function ThemeToggle() {
  const t = useTheme();
  const { setPref } = useThemePref();
  return (
    <Pressable
      onPress={() => setPref(t.dark ? 'light' : 'dark')}
      accessibilityRole="button"
      accessibilityLabel={t.dark ? 'Switch to light mode' : 'Switch to dark mode'}
      testID="theme-toggle"
      style={{ paddingHorizontal: 8, paddingVertical: 6 }}>
      <Ionicons name={t.dark ? 'sunny-outline' : 'moon-outline'} size={21} color={t.ink} />
    </Pressable>
  );
}

const OPTIONS: { key: ThemePref; label: string; icon: React.ComponentProps<typeof Ionicons>['name'] }[] = [
  { key: 'system', label: 'Auto', icon: 'phone-portrait-outline' },
  { key: 'light', label: 'Light', icon: 'sunny-outline' },
  { key: 'dark', label: 'Dark', icon: 'moon-outline' },
];

/** Auto / Light / Dark segmented control for Profile. */
export function ThemePicker() {
  const t = useTheme();
  const { pref, setPref } = useThemePref();
  return (
    <View style={{ flexDirection: 'row', backgroundColor: t.bg, borderWidth: 1, borderColor: t.line, borderRadius: 10, padding: 3, gap: 3 }} accessibilityRole="radiogroup">
      {OPTIONS.map(o => {
        const on = pref === o.key;
        return (
          <Pressable
            key={o.key}
            onPress={() => setPref(o.key)}
            accessibilityRole="radio"
            accessibilityState={{ selected: on }}
            testID={`theme-${o.key}`}
            style={{ flex: 1, flexDirection: 'row', gap: 6, alignItems: 'center', justifyContent: 'center', paddingVertical: 9, borderRadius: 8, backgroundColor: on ? t.card : 'transparent', borderWidth: on ? 1 : 0, borderColor: t.line }}>
            <Ionicons name={o.icon} size={16} color={on ? t.accent : t.muted} />
            <Text style={{ color: on ? t.ink : t.muted, fontWeight: on ? '700' : '500', fontSize: 14 }}>{o.label}</Text>
          </Pressable>
        );
      })}
    </View>
  );
}
