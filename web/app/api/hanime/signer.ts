// Pure Node.js WASM signer — replaces puppeteer-based signing
import { readFileSync } from "node:fs";
import { join } from "node:path";

const WASM_PATH = join(process.cwd(), ".next", "hanime-cache", "signer.wasm");

let wasmInstance: WebAssembly.Instance | null = null;
let memory: WebAssembly.Memory;
let HEAPU8: Uint8Array;
let HEAPU32: Uint32Array;
let result = { signature: "", time: 0 };
let evPtr = 0;
let dataPtr = 0;

function UTF8ToString(ptr: number): string {
  if (!ptr) return "";
  let end = ptr;
  while (HEAPU8[end]) end++;
  return new TextDecoder().decode(HEAPU8.subarray(ptr, end));
}

function stringToUTF8(str: string, outPtr: number, maxBytes: number) {
  const bytes = new TextEncoder().encode(str);
  HEAPU8.set(bytes.subarray(0, Math.min(bytes.length, maxBytes - 1)), outPtr);
  HEAPU8[outPtr + Math.min(bytes.length, maxBytes - 1)] = 0;
}

function AsciiToString(ptr: number): string {
  let s = "";
  while (HEAPU8[ptr]) s += String.fromCharCode(HEAPU8[ptr++]);
  return s;
}

const ASM_CONSTS: Record<number, (...args: number[]) => number | void> = {
  17392: () => Math.floor(Date.now() / 1000),
  17442: ($0: number, $1: number) => {
    result.signature = UTF8ToString($0);
    result.time = $1;
  },
};

function readEmAsmArgs(sigPtr: number, argbuf: number): number[] {
  HEAPU8 = new Uint8Array(memory.buffer);
  HEAPU32 = new Uint32Array(memory.buffer);
  const args: number[] = [];
  let buf = argbuf >> 2;
  let ch: number;
  while ((ch = HEAPU8[sigPtr++])) {
    const isDouble = ch === 100;
    if (isDouble) buf += buf & 1;
    if (isDouble) {
      args.push(new Float64Array(memory.buffer)[buf++ >> 1]);
    } else {
      args.push(HEAPU32[buf]);
      ++buf;
    }
  }
  return args;
}

function runEmAsmFunction(code: number, sigPtr: number, argbuf: number): number {
  HEAPU8 = new Uint8Array(memory.buffer);
  HEAPU32 = new Uint32Array(memory.buffer);
  const fn = ASM_CONSTS[code];
  if (!fn) return 0;
  return (fn(...(sigPtr ? readEmAsmArgs(sigPtr, argbuf) : [])) ?? 0) as number;
}

// Emval minimal stubs
const emval_handles: unknown[] = [undefined, undefined, undefined, undefined, undefined, globalThis, {}];
const Emval = {
  toHandle(v: unknown) {
    const h = emval_handles.length;
    emval_handles[h] = v;
    emval_handles[h + 1] = 1;
    return h;
  },
  toValue(h: number) {
    return emval_handles[h] as any;
  },
};

async function loadWasm() {
  if (wasmInstance) return;

  // Fake browser globals the WASM reads: window.top.location.origin
  (globalThis as any).window ??= globalThis;
  (globalThis as any).top ??= globalThis;
  (globalThis as any).location ??= { origin: "https://hanime.tv", href: "https://hanime.tv/" };

  const wasmBuf = readFileSync(WASM_PATH);
  const imports = {
    a: {
      a: () => {}, b: () => {}, c: () => {}, d: () => {}, e: () => {}, f: () => {},
      g: runEmAsmFunction,
      h: () => {}, i: () => 0, j: () => {}, k: () => 0,
      l: (handle: number, key: number) => Emval.toHandle(Emval.toValue(handle)?.[Emval.toValue(key)]),
      m: (v: number) => Emval.toHandle(UTF8ToString(v)),
      n: () => {}, o: () => {},
      p: (name: number) =>
        name === 0 ? Emval.toHandle(globalThis) : Emval.toHandle((globalThis as any)[AsciiToString(name)]),
      q: () => {}, r: () => {}, s: () => {}, t: () => 0,
      u: (cp: number, sp: number) => {
        HEAPU32[cp >> 2] = 0;
        HEAPU32[sp >> 2] = 0;
        return 0;
      },
      v: () => { throw new Error("abort"); },
      w: () => { throw new Error("OOM"); },
      x: (ptr: number) => { throw new Error("ex:" + ptr); },
      y: () => {},
    },
  };

  const { instance } = await WebAssembly.instantiate(wasmBuf, imports);
  wasmInstance = instance;
  memory = instance.exports.z as WebAssembly.Memory;
  HEAPU8 = new Uint8Array(memory.buffer);
  HEAPU32 = new Uint32Array(memory.buffer);

  // _main (export C)
  (instance.exports.C as Function)(0, 0);

  // allocate string pointers in heap (above stack at 86000)
  const heapTop = 86016;
  evPtr = heapTop;
  dataPtr = heapTop + 16;
  stringToUTF8("e", evPtr, 8);
  stringToUTF8("{}", dataPtr, 8);
}

export async function generateSignature(): Promise<{ signature: string; time: number }> {
  await loadWasm();
  result = { signature: "", time: 0 };
  (wasmInstance!.exports.B as Function)(evPtr, dataPtr);
  return { signature: result.signature, time: result.time };
}
