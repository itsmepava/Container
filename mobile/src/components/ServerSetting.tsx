import React, { useEffect, useState } from 'react';
import { Text, View } from 'react-native';
import { Banner, Button, Field } from '@/components/ui';
import { ApiError, getServer, loadServer, needsServer, setServer } from '@/lib/api';
import { useTheme } from '@/lib/theme';

/** The Eimsky server this app talks to. Shown on the sign-in screen so a test
 *  build can point at a computer on the same Wi-Fi. */
export function ServerSetting() {
  const t = useTheme();
  const [server, setCurrent] = useState(getServer());
  const [open, setOpen] = useState(false);
  const [input, setInput] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    loadServer().then(() => {
      setCurrent(getServer());
      if (needsServer()) setOpen(true);
    });
  }, []);

  async function save() {
    setError('');
    setBusy(true);
    try {
      setCurrent(await setServer(input));
      setOpen(false);
    } catch (e) {
      setError((e as ApiError).message);
    } finally {
      setBusy(false);
    }
  }

  if (!open) {
    return (
      <Text style={{ color: t.muted, fontSize: 13, textAlign: 'center' }}>
        Server: {server.replace(/^https?:\/\//, '')} ·{' '}
        <Text style={{ color: t.brand, fontWeight: '700' }} onPress={() => { setInput(server); setOpen(true); }} accessibilityRole="button" testID="server-change">Change</Text>
      </Text>
    );
  }
  return (
    <View style={{ gap: 8, borderTopWidth: 1, borderTopColor: t.line, paddingTop: 14 }} testID="server-setting">
      <Field
        label="Eimsky server"
        help="For testing: the address ./start.sh prints for phones, e.g. 192.168.1.20:8080"
        value={input}
        onChangeText={setInput}
        placeholder="192.168.1.20:8080"
        autoCapitalize="none"
        autoCorrect={false}
        keyboardType="url"
        testID="server-input"
      />
      {error ? <Banner tone="red" text={error} /> : null}
      <Button title="Connect" kind="secondary" onPress={save} loading={busy} disabled={!input.trim()} testID="server-save" />
      {!needsServer() ? <Button title="Cancel" kind="ghost" onPress={() => { setOpen(false); setError(''); }} /> : null}
    </View>
  );
}
