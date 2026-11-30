import { normalizeServer } from '@/lib/api';

jest.mock('@/lib/storage', () => ({ getItem: async () => null, setItem: async () => {} }));

describe('normalizeServer', () => {
  it('adds the scheme and the demo port to a bare IP address', () => {
    expect(normalizeServer('192.168.1.20')).toBe('http://192.168.1.20:8080');
    expect(normalizeServer(' http://192.168.1.20/ ')).toBe('http://192.168.1.20:8080');
  });
  it('keeps an address that already has a port or a name', () => {
    expect(normalizeServer('192.168.1.20:9000')).toBe('http://192.168.1.20:9000');
    expect(normalizeServer('https://app.eimsky.com')).toBe('https://app.eimsky.com');
    expect(normalizeServer('')).toBe('');
  });
});
