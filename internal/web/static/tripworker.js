const ALPHABET = './0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz';
const CHAR_VAL = new Uint8Array(128);
for (let i = 0; i < ALPHABET.length; i++) CHAR_VAL[ALPHABET.charCodeAt(i)] = i;

const PASS_CHARS = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz.-_+=!@$%^*()';
const PASS_CODES = new Uint8Array(PASS_CHARS.length);
for (let i = 0; i < PASS_CHARS.length; i++) PASS_CODES[i] = PASS_CHARS.charCodeAt(i);
const RAND_LIMIT = Math.floor(256 / PASS_CODES.length) * PASS_CODES.length;

const PC1 = [
  57, 49, 41, 33, 25, 17, 9, 1, 58, 50, 42, 34, 26, 18,
  10, 2, 59, 51, 43, 35, 27, 19, 11, 3, 60, 52, 44, 36,
  63, 55, 47, 39, 31, 23, 15, 7, 62, 54, 46, 38, 30, 22,
  14, 6, 61, 53, 45, 37, 29, 21, 13, 5, 28, 20, 12, 4,
];
const ROTS = [1, 1, 2, 2, 2, 2, 2, 2, 1, 2, 2, 2, 2, 2, 2, 1];
const PC2 = [
  14, 17, 11, 24, 1, 5, 3, 28, 15, 6, 21, 10,
  23, 19, 12, 4, 26, 8, 16, 7, 27, 20, 13, 2,
  41, 52, 31, 37, 47, 55, 30, 40, 51, 45, 33, 48,
  44, 49, 39, 56, 34, 53, 46, 42, 50, 36, 29, 32,
];
const P = [
  16, 7, 20, 21, 29, 12, 28, 17, 1, 15, 23, 26, 5, 18, 31, 10,
  2, 8, 24, 14, 32, 27, 3, 9, 19, 13, 30, 6, 22, 11, 4, 25,
];
const FP = [
  40, 8, 48, 16, 56, 24, 64, 32, 39, 7, 47, 15, 55, 23, 63, 31,
  38, 6, 46, 14, 54, 22, 62, 30, 37, 5, 45, 13, 53, 21, 61, 29,
  36, 4, 44, 12, 52, 20, 60, 28, 35, 3, 43, 11, 51, 19, 59, 27,
  34, 2, 42, 10, 50, 18, 58, 26, 33, 1, 41, 9, 49, 17, 57, 25,
];
const S = [
  [14, 4, 13, 1, 2, 15, 11, 8, 3, 10, 6, 12, 5, 9, 0, 7, 0, 15, 7, 4, 14, 2, 13, 1, 10, 6, 12, 11, 9, 5, 3, 8, 4, 1, 14, 8, 13, 6, 2, 11, 15, 12, 9, 7, 3, 10, 5, 0, 15, 12, 8, 2, 4, 9, 1, 7, 5, 11, 3, 14, 10, 0, 6, 13],
  [15, 1, 8, 14, 6, 11, 3, 4, 9, 7, 2, 13, 12, 0, 5, 10, 3, 13, 4, 7, 15, 2, 8, 14, 12, 0, 1, 10, 6, 9, 11, 5, 0, 14, 7, 11, 10, 4, 13, 1, 5, 8, 12, 6, 9, 3, 2, 15, 13, 8, 10, 1, 3, 15, 4, 2, 11, 6, 7, 12, 0, 5, 14, 9],
  [10, 0, 9, 14, 6, 3, 15, 5, 1, 13, 12, 7, 11, 4, 2, 8, 13, 7, 0, 9, 3, 4, 6, 10, 2, 8, 5, 14, 12, 11, 15, 1, 13, 6, 4, 9, 8, 15, 3, 0, 11, 1, 2, 12, 5, 10, 14, 7, 1, 10, 13, 0, 6, 9, 8, 7, 4, 15, 14, 3, 11, 5, 2, 12],
  [7, 13, 14, 3, 0, 6, 9, 10, 1, 2, 8, 5, 11, 12, 4, 15, 13, 8, 11, 5, 6, 15, 0, 3, 4, 7, 2, 12, 1, 10, 14, 9, 10, 6, 9, 0, 12, 11, 7, 13, 15, 1, 3, 14, 5, 2, 8, 4, 3, 15, 0, 6, 10, 1, 13, 8, 9, 4, 5, 11, 12, 7, 2, 14],
  [2, 12, 4, 1, 7, 10, 11, 6, 8, 5, 3, 15, 13, 0, 14, 9, 14, 11, 2, 12, 4, 7, 13, 1, 5, 0, 15, 10, 3, 9, 8, 6, 4, 2, 1, 11, 10, 13, 7, 8, 15, 9, 12, 5, 6, 3, 0, 14, 11, 8, 12, 7, 1, 14, 2, 13, 6, 15, 0, 9, 10, 4, 5, 3],
  [12, 1, 10, 15, 9, 2, 6, 8, 0, 13, 3, 4, 14, 7, 5, 11, 10, 15, 4, 2, 7, 12, 9, 5, 6, 1, 13, 14, 0, 11, 3, 8, 9, 14, 15, 5, 2, 8, 12, 3, 7, 0, 4, 10, 1, 13, 11, 6, 4, 3, 2, 12, 9, 5, 15, 10, 11, 14, 1, 7, 6, 0, 8, 13],
  [4, 11, 2, 14, 15, 0, 8, 13, 3, 12, 9, 7, 5, 10, 6, 1, 13, 0, 11, 7, 4, 9, 1, 10, 14, 3, 5, 12, 2, 15, 8, 6, 1, 4, 11, 13, 12, 3, 7, 14, 10, 15, 6, 8, 0, 5, 9, 2, 6, 11, 13, 8, 1, 4, 10, 7, 9, 5, 0, 15, 14, 2, 3, 12],
  [13, 2, 8, 4, 6, 15, 11, 1, 10, 9, 3, 14, 5, 0, 12, 7, 1, 15, 13, 8, 10, 3, 7, 4, 12, 5, 6, 11, 0, 14, 9, 2, 7, 11, 4, 1, 9, 12, 14, 2, 0, 6, 10, 13, 15, 3, 5, 8, 2, 1, 14, 7, 4, 10, 8, 13, 15, 12, 9, 0, 3, 5, 6, 11],
];

const SP = Array.from({ length: 8 }, (_, box) => {
  const table = new Uint32Array(64);
  const shift = 28 - box * 4;
  for (let six = 0; six < 64; six++) {
    const row = ((six & 0x20) >> 4) | (six & 1);
    const col = (six >> 1) & 0x0f;
    const raw = (S[box][row * 16 + col] << shift) >>> 0;
    let out = 0;
    for (let i = 0; i < 32; i++) {
      if ((raw >>> (32 - P[i])) & 1) out |= 1 << (31 - i);
    }
    table[six] = out >>> 0;
  }
  return table;
});

const SP0 = SP[0], SP1 = SP[1], SP2 = SP[2], SP3 = SP[3];
const SP4 = SP[4], SP5 = SP[5], SP6 = SP[6], SP7 = SP[7];

const KHI = new Uint32Array(16);
const KLO = new Uint32Array(16);

function normSaltByte(c) {
  if (c < 46 || c > 122) return 46;
  if (c >= 58 && c <= 64) return c + 7;
  if (c >= 91 && c <= 96) return c + 6;
  return c;
}

function makeSaltMask(s0, s1) {
  const salt = CHAR_VAL[normSaltByte(s0)] | (CHAR_VAL[normSaltByte(s1)] << 6);
  let mask = 0;
  for (let i = 0; i < 12; i++) {
    if ((salt >>> i) & 1) mask |= 1 << (23 - i);
  }
  return mask;
}

function setKey(bytes) {
  let kHi = 0;
  let kLo = 0;
  for (let i = 0; i < 4; i++) kHi = (kHi << 8) | ((bytes[i] & 0x7f) << 1);
  for (let i = 4; i < 8; i++) kLo = (kLo << 8) | ((bytes[i] & 0x7f) << 1);
  let c = 0;
  let d = 0;
  for (let i = 0; i < 56; i++) {
    const pos = PC1[i];
    const bit = pos <= 32 ? (kHi >>> (32 - pos)) & 1 : (kLo >>> (64 - pos)) & 1;
    if (i < 28) c = (c << 1) | bit;
    else d = (d << 1) | bit;
  }
  for (let round = 0; round < 16; round++) {
    const rot = ROTS[round];
    c = ((c << rot) | (c >>> (28 - rot))) & 0x0fffffff;
    d = ((d << rot) | (d >>> (28 - rot))) & 0x0fffffff;
    let hi = 0;
    let lo = 0;
    for (let i = 0; i < 24; i++) {
      const pos = PC2[i];
      const bit = pos <= 28 ? (c >>> (28 - pos)) & 1 : (d >>> (56 - pos)) & 1;
      hi = (hi << 1) | bit;
    }
    for (let i = 24; i < 48; i++) {
      const pos = PC2[i];
      const bit = pos <= 28 ? (c >>> (28 - pos)) & 1 : (d >>> (56 - pos)) & 1;
      lo = (lo << 1) | bit;
    }
    KHI[round] = hi;
    KLO[round] = lo;
  }
}

function desTrip(bytes) {
  setKey(bytes);
  const saltMask = makeSaltMask(bytes[1], bytes[2]);

  let l = 0;
  let r = 0;
  for (let iter = 0; iter < 25; iter++) {
    for (let round = 0; round < 16; round++) {
      let eHi = (((r & 1) << 23) | ((r >>> 9) & 0x7c0000) | ((r >>> 11) & 0x03f000) | ((r >>> 13) & 0x000fc0) | ((r >>> 15) & 0x00003f)) >>> 0;
      let eLo = ((((r >>> 11) & 0x3f) << 18) | (((r >>> 7) & 0x3f) << 12) | (((r >>> 3) & 0x3f) << 6) | ((r & 0x1f) << 1) | (r >>> 31)) >>> 0;
      const swap = (eHi ^ eLo) & saltMask;
      eHi = (eHi ^ swap) ^ KHI[round];
      eLo = (eLo ^ swap) ^ KLO[round];
      const f = (
        SP0[(eHi >>> 18) & 0x3f] |
        SP1[(eHi >>> 12) & 0x3f] |
        SP2[(eHi >>> 6) & 0x3f] |
        SP3[eHi & 0x3f] |
        SP4[(eLo >>> 18) & 0x3f] |
        SP5[(eLo >>> 12) & 0x3f] |
        SP6[(eLo >>> 6) & 0x3f] |
        SP7[eLo & 0x3f]
      ) >>> 0;
      const nextR = (l ^ f) >>> 0;
      l = r;
      r = nextR;
    }
    const tmp = l;
    l = r;
    r = tmp;
  }

  let outHi = 0;
  let outLo = 0;
  for (let i = 0; i < 32; i++) {
    const pos = FP[i];
    const bit = pos <= 32 ? (l >>> (32 - pos)) & 1 : (r >>> (64 - pos)) & 1;
    outHi = (outHi << 1) | bit;
  }
  for (let i = 32; i < 64; i++) {
    const pos = FP[i];
    const bit = pos <= 32 ? (l >>> (32 - pos)) & 1 : (r >>> (64 - pos)) & 1;
    outLo = (outLo << 1) | bit;
  }
  outHi >>>= 0;
  outLo >>>= 0;

  let res = '!';
  // Skip the first 6-bit char (index 0) to take the last 10 of 11 DES crypt output chars.
  res += ALPHABET[(outHi >>> 20) & 0x3f];
  res += ALPHABET[(outHi >>> 14) & 0x3f];
  res += ALPHABET[(outHi >>> 8) & 0x3f];
  res += ALPHABET[(outHi >>> 2) & 0x3f];
  res += ALPHABET[((outHi & 0x03) << 4) | (outLo >>> 28)];
  res += ALPHABET[(outLo >>> 22) & 0x3f];
  res += ALPHABET[(outLo >>> 16) & 0x3f];
  res += ALPHABET[(outLo >>> 10) & 0x3f];
  res += ALPHABET[(outLo >>> 4) & 0x3f];
  res += ALPHABET[(outLo & 0x0f) << 2];
  return res;
}

function matches(trip, patterns, position, caseSensitive) {
  const hay = caseSensitive ? trip.slice(1) : trip.slice(1).toLowerCase();
  for (let i = 0; i < patterns.length; i++) {
    const p = patterns[i];
    if (position === 'start') {
      if (hay.startsWith(p)) return true;
    } else if (position === 'end') {
      if (hay.endsWith(p)) return true;
    } else if (hay.includes(p)) {
      return true;
    }
  }
  return false;
}

self.onmessage = (event) => {
  const { patterns: rawPatterns, position, caseSensitive } = event.data;
  const patterns = caseSensitive ? rawPatterns : rawPatterns.map((p) => p.toLowerCase());
  const buf = new Uint8Array(8);
  const randBuf = new Uint8Array(40000);
  let randPos = randBuf.length;
  const batch = 4000;

  while (true) {
    const found = [];
    for (let i = 0; i < batch; i++) {
      for (let j = 0; j < 8; j++) {
        let v;
        do {
          if (randPos >= randBuf.length) {
            crypto.getRandomValues(randBuf);
            randPos = 0;
          }
          v = randBuf[randPos++];
        } while (v >= RAND_LIMIT);
        buf[j] = PASS_CODES[v % PASS_CODES.length];
      }
      const trip = desTrip(buf);
      if (matches(trip, patterns, position, caseSensitive)) {
        let pass = '';
        for (let j = 0; j < 8; j++) pass += String.fromCharCode(buf[j]);
        found.push({ pass, trip });
      }
    }
    postMessage({ count: batch, found });
  }
};
